package config

import (
	"encoding/json"
	"github.com/hookline/hookline/internal/audit"
	"os"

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
	// Choosing the migrations directory based on the database used.
	// The migration files live in the migrations/ directory of the dialect.
	// The previous migration library searched the tree below this path;
	// goose v3 only reads the directory itself, so name it exactly.
	config.MigrationsPath = config.MigrationsPath + config.DBName + "/migrations"
	// Explicitly set the TestFlag to false to prevent config.json overrides
	config.TestFlag = false
	return config, nil
}
