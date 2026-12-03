package config

import (
	"encoding/json"
	"errors"
	"github.com/hookline/hookline/internal/audit"
	"os"
	"strconv"
	"strings"

	log "github.com/hookline/hookline/internal/logger"
)

// AdminServer represents the Admin server configuration details
type AdminServer struct {
	ListenURL            string   `json:"listen_url"`
	UseTLS               bool     `json:"use_tls"`
	CertPath             string   `json:"cert_path"`
	KeyPath              string   `json:"key_path"`
	CSRFKey              string   `json:"csrf_key"`
	AllowedInternalHosts []string `json:"allowed_internal_hosts"`
	TrustedOrigins       []string `json:"trusted_origins"`
}

// PhishServer represents the Phish server configuration details
type PhishServer struct {
	ListenURL string `json:"listen_url"`
	UseTLS    bool   `json:"use_tls"`
	CertPath  string `json:"cert_path"`
	KeyPath   string `json:"key_path"`
}

// WebAuthn configures sign-in with FIDO2 security keys. Without an rp_id
// no key can be registered or used.
type WebAuthn struct {
	// RPID is the domain the keys are bound to: the host name of the admin
	// interface without scheme and port, e.g. "hookline.example.com". Keys
	// registered for one RPID do not work for another.
	RPID string `json:"rp_id"`
	// RPDisplayName is the name the browser shows while a key is used.
	RPDisplayName string `json:"rp_display_name"`
	// RPOrigins are the origins the admin interface is opened from, e.g.
	// "https://hookline.example.com". Defaults to https://<rp_id>.
	RPOrigins []string `json:"rp_origins"`
	// RequiredForSuperAdmin decides whether a Super Admin needs a security
	// key. Unset: required from the moment they have registered one. True:
	// they must register one at their next login. False: optional.
	RequiredForSuperAdmin *bool `json:"required_for_super_admin"`
}

// Config represents the configuration information.
type Config struct {
	AdminConf      AdminServer `json:"admin_server"`
	PhishConf      PhishServer `json:"phish_server"`
	DBName         string      `json:"db_name"`
	DBPath         string      `json:"db_path"`
	DBSSLCaPath    string      `json:"db_sslca_path"`
	MigrationsPath string      `json:"migrations_prefix"`
	TestFlag       bool        `json:"test_flag"`
	ContactAddress string      `json:"contact_address"`
	Logging        *log.Config `json:"logging"`
	// AuditLog configures the audit trail (see internal/audit). Off unless
	// enabled.
	AuditLog *audit.Config `json:"audit_log"`
	// WebAuthn configures sign-in with security keys (see internal/fido2).
	WebAuthn *WebAuthn `json:"webauthn"`
}

// Version contains the current gophish version
var Version = ""

// ServerName is the server type that is returned in the transparency response.
const ServerName = "gophish"

// DBNameEnvVar and DBPathEnvVar override db_name and db_path from the
// config file when set.
const (
	DBNameEnvVar = "HOOKLINE_DB_NAME"
	DBPathEnvVar = "HOOKLINE_DB_PATH"
	// AuditLogPathEnvVar turns the audit log on and names its file.
	AuditLogPathEnvVar = "HOOKLINE_AUDIT_LOG_PATH"
	// The WebAuthn settings, for deployments configured through the
	// environment. Origins are separated by commas.
	WebAuthnRPIDEnvVar          = "HOOKLINE_WEBAUTHN_RP_ID"
	WebAuthnRPDisplayNameEnvVar = "HOOKLINE_WEBAUTHN_RP_DISPLAY_NAME"
	WebAuthnRPOriginsEnvVar     = "HOOKLINE_WEBAUTHN_RP_ORIGINS"
	WebAuthnSuperAdminEnvVar    = "HOOKLINE_WEBAUTHN_REQUIRED_FOR_SUPER_ADMIN"
)

// LoadConfig loads the configuration from the specified filepath
func LoadConfig(filepath string) (*Config, error) {
	// Get the config file
	configFile, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}
	config := &Config{}
	err = json.Unmarshal(configFile, config)
	if err != nil {
		return nil, err
	}
	if config.Logging == nil {
		config.Logging = &log.Config{}
	}
	// The database can be pointed elsewhere without editing config.json,
	// which is what the Docker deployment does (see .env.example). An
	// empty variable counts as unset.
	if name := os.Getenv(DBNameEnvVar); name != "" {
		config.DBName = name
	}
	if path := os.Getenv(DBPathEnvVar); path != "" {
		config.DBPath = path
	}
	if path := os.Getenv(AuditLogPathEnvVar); path != "" {
		config.AuditLog = &audit.Config{Enabled: true, Path: path}
	}
	if err := applyWebAuthnEnv(config); err != nil {
		return nil, err
	}
	// Choosing the migrations directory based on the database used.
	// The migration files live in the migrations/ directory of the dialect.
	// The previous migration library searched the tree below this path;
	// goose v3 only reads the directory itself, so name it exactly.
	config.MigrationsPath = config.MigrationsPath + config.DBName + "/migrations"
	// Explicitly set the TestFlag to false to prevent config.json overrides
	config.TestFlag = false
	return config, nil
}

// applyWebAuthnEnv lets the environment override the webauthn section.
func applyWebAuthnEnv(config *Config) error {
	section := func() *WebAuthn {
		if config.WebAuthn == nil {
			config.WebAuthn = &WebAuthn{}
		}
		return config.WebAuthn
	}
	if id := os.Getenv(WebAuthnRPIDEnvVar); id != "" {
		section().RPID = id
	}
	if name := os.Getenv(WebAuthnRPDisplayNameEnvVar); name != "" {
		section().RPDisplayName = name
	}
	if origins := os.Getenv(WebAuthnRPOriginsEnvVar); origins != "" {
		list := []string{}
		for _, o := range strings.Split(origins, ",") {
			if o = strings.TrimSpace(o); o != "" {
				list = append(list, o)
			}
		}
		section().RPOrigins = list
	}
	if required := os.Getenv(WebAuthnSuperAdminEnvVar); required != "" {
		value, err := strconv.ParseBool(required)
		if err != nil {
			return errors.New(WebAuthnSuperAdminEnvVar + " must be true or false")
		}
		section().RequiredForSuperAdmin = &value
	}
	return nil
}
