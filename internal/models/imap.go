package models

import (
	"errors"
	"net"
	"time"

	"github.com/hookline/hookline/internal/crypto"
	log "github.com/hookline/hookline/internal/logger"
	"gorm.io/gorm"
)

const DefaultIMAPFolder = "INBOX"
const DefaultIMAPFreq = 60 // Every 60 seconds

// IMAP contains the attributes needed to handle logging into an IMAP server to check
// for reported emails
type IMAP struct {
	UserId                      int64     `json:"-" gorm:"column:user_id"`
	Enabled                     bool      `json:"enabled"`
	Host                        string    `json:"host"`
	Port                        uint16    `json:"port,string,omitempty"`
	Username                    string    `json:"username"`
	Password                    string    `json:"password"`
	TLS                         bool      `json:"tls"`
	IgnoreCertErrors            bool      `json:"ignore_cert_errors"`
	Folder                      string    `json:"folder"`
	RestrictDomain              string    `json:"restrict_domain"`
	DeleteReportedCampaignEmail bool      `json:"delete_reported_campaign_email"`
	LastLogin                   time.Time `json:"last_login,omitempty"`
	ModifiedDate                time.Time `json:"modified_date"`
	IMAPFreq                    uint32    `json:"imap_freq,string,omitempty"`

	// ConsecutiveLoginErrors counts the logins that failed since the last
	// successful one; LastLoginError is the message of the latest failure.
	ConsecutiveLoginErrors uint32 `json:"consecutive_login_errors" gorm:"column:consecutive_login_errors"`
	LastLoginError         string `json:"last_login_error" gorm:"column:last_login_error"`
	// NonCampaignEmailsCount counts reported emails that did not belong to
	// a campaign, i.e. mail somebody should look at.
	NonCampaignEmailsCount uint32 `json:"non_campaign_emails_count" gorm:"column:non_campaign_emails_count"`

	// AuthType selects the login: IMAPAuthTypeBasic (username and
	// password, the default) or IMAPAuthTypeOAuth2.
	AuthType      string `json:"auth_type" gorm:"column:auth_type"`
	OAuthProvider string `json:"oauth_provider" gorm:"column:oauth_provider"`
	// OAuthTenantID is the directory (tenant) id; Microsoft only.
	OAuthTenantID string `json:"oauth_tenant_id" gorm:"column:oauth_tenant_id"`
	OAuthClientID string `json:"oauth_client_id" gorm:"column:oauth_client_id"`
	// OAuthClientSecret is accepted when saving and never returned; an
	// empty value keeps the stored one. Encrypted at rest.
	OAuthClientSecret string `json:"oauth_client_secret,omitempty" gorm:"column:oauth_client_secret"`
	// The tokens are written by the OAuth2 callback and read by
	// GetValidAccessToken only. Encrypted at rest, never part of a response.
	OAuthRefreshToken string     `json:"-" gorm:"column:oauth_refresh_token"`
	OAuthAccessToken  string     `json:"-" gorm:"column:oauth_access_token"`
	OAuthTokenExpiry  *time.Time `json:"-" gorm:"column:oauth_token_expiry"`
	// OAuthConnected and OAuthClientSecretSet tell a client what is stored
	// without revealing it.
	OAuthConnected       bool `json:"oauth_connected" gorm:"-"`
	OAuthClientSecretSet bool `json:"oauth_client_secret_set" gorm:"-"`
}

// IMAP login types, see IMAP.AuthType.
const (
	IMAPAuthTypeBasic  = "basic"
	IMAPAuthTypeOAuth2 = "oauth2"
)

// OAuth2 providers for the reporting mailbox, see IMAP.OAuthProvider.
const (
	OAuthProviderMicrosoft = "microsoft"
	OAuthProviderGoogle    = "google"
)

// ErrIMAPInvalidAuthType is thrown when AuthType is neither "basic" nor
// "oauth2"
var ErrIMAPInvalidAuthType = errors.New("Invalid IMAP authentication type")

// ErrInvalidOAuthProvider is thrown when the OAuth2 provider is missing or
// not supported
var ErrInvalidOAuthProvider = errors.New("Choose Microsoft 365 or Google as the OAuth2 provider")

// ErrOAuthClientIDNotSpecified is thrown when OAuth2 is selected without a
// client ID
var ErrOAuthClientIDNotSpecified = errors.New("No OAuth2 client ID specified")

// ErrOAuthClientSecretNotSpecified is thrown when OAuth2 is selected
// without a client secret
var ErrOAuthClientSecretNotSpecified = errors.New("No OAuth2 client secret specified")

// ErrOAuthTenantIDNotSpecified is thrown when Microsoft is selected without
// a tenant ID
var ErrOAuthTenantIDNotSpecified = errors.New("No tenant ID specified")

// ErrOAuthNeedsEncryption is thrown when OAuth2 is selected on an instance
// without an encryption key: the client secret and the tokens are only
// ever stored encrypted. Reported when saving, before anyone goes through
// the provider's consent screen.
var ErrOAuthNeedsEncryption = errors.New("OAuth2 needs " + crypto.KeyEnvVar + " to be set: its tokens are only stored encrypted")

// ErrIMAPHostNotSpecified is thrown when there is no Host specified
// in the IMAP configuration
var ErrIMAPHostNotSpecified = errors.New("No IMAP Host specified")

// ErrIMAPPortNotSpecified is thrown when there is no Port specified
// in the IMAP configuration
var ErrIMAPPortNotSpecified = errors.New("No IMAP Port specified")

// ErrInvalidIMAPHost indicates that the IMAP server string is invalid
var ErrInvalidIMAPHost = errors.New("Invalid IMAP server address")

// ErrInvalidIMAPPort indicates that the IMAP Port is invalid
var ErrInvalidIMAPPort = errors.New("Invalid IMAP Port")

// ErrIMAPUsernameNotSpecified is thrown when there is no Username specified
// in the IMAP configuration
var ErrIMAPUsernameNotSpecified = errors.New("No Username specified")

// ErrIMAPPasswordNotSpecified is thrown when there is no Password specified
// in the IMAP configuration
var ErrIMAPPasswordNotSpecified = errors.New("No Password specified")

// ErrInvalidIMAPFreq is thrown when the frequency for polling the
// IMAP server is invalid
var ErrInvalidIMAPFreq = errors.New("Invalid polling frequency")

// TableName specifies the database tablename for Gorm to use
func (im IMAP) TableName() string {
	return "imap"
}

// Validate ensures that IMAP configs/connections are valid
func (im *IMAP) Validate() error {
	switch {
	case im.Host == "":
		return ErrIMAPHostNotSpecified
	case im.Port == 0:
		return ErrIMAPPortNotSpecified
	case im.Username == "":
		return ErrIMAPUsernameNotSpecified
	}
	if im.AuthType == "" {
		im.AuthType = IMAPAuthTypeBasic
	}
	switch im.AuthType {
	case IMAPAuthTypeBasic:
		if im.Password == "" {
			return ErrIMAPPasswordNotSpecified
		}
	case IMAPAuthTypeOAuth2:
		switch {
		case im.OAuthProvider != OAuthProviderMicrosoft && im.OAuthProvider != OAuthProviderGoogle:
			return ErrInvalidOAuthProvider
		case im.OAuthClientID == "":
			return ErrOAuthClientIDNotSpecified
		case im.OAuthClientSecret == "":
			return ErrOAuthClientSecretNotSpecified
		case im.OAuthProvider == OAuthProviderMicrosoft && im.OAuthTenantID == "":
			return ErrOAuthTenantIDNotSpecified
		case !crypto.Enabled():
			return ErrOAuthNeedsEncryption
		}
	default:
		return ErrIMAPInvalidAuthType
	}

	// Set the default value for Folder
	if im.Folder == "" {
		im.Folder = DefaultIMAPFolder
	}

	// Make sure im.Host is an IP or hostname. NB will fail if unable to resolve the hostname.
	ip := net.ParseIP(im.Host)
	_, err := net.LookupHost(im.Host)
	if ip == nil && err != nil {
		return ErrInvalidIMAPHost
	}

	// The type caps the port at 65535, so only zero is out of range.
	if im.Port < 1 {
		return ErrInvalidIMAPPort
	}

	// Make sure the polling frequency is between every 30 seconds and every year
	// If not set it to the default
	if im.IMAPFreq < 30 || im.IMAPFreq > 31540000 {
		im.IMAPFreq = DefaultIMAPFreq
	}

	return nil
}

// decrypt replaces the encrypted Username, Password and OAuth2 client
// secret with their plaintext, in place. It's a no-op for values that were
// never encrypted, so it's safe to call on rows written before encryption
// was enabled. The tokens stay as stored; GetValidAccessToken reads them.
func (im *IMAP) decrypt() error {
	username, err := crypto.Decrypt(im.Username)
	if err != nil {
		return err
	}
	password, err := crypto.Decrypt(im.Password)
	if err != nil {
		return err
	}
	secret, err := crypto.Decrypt(im.OAuthClientSecret)
	if err != nil {
		return err
	}
	im.Username, im.Password, im.OAuthClientSecret = username, password, secret
	im.OAuthConnected = im.OAuthRefreshToken != ""
	im.OAuthClientSecretSet = secret != ""
	return nil
}

// sameOAuthAccount reports whether two configurations name the same OAuth2
// application and mailbox, so that a grant given for one holds for the
// other.
func (im *IMAP) sameOAuthAccount(other *IMAP) bool {
	return im.AuthType == IMAPAuthTypeOAuth2 && other.AuthType == IMAPAuthTypeOAuth2 &&
		im.OAuthProvider == other.OAuthProvider && im.OAuthTenantID == other.OAuthTenantID &&
		im.OAuthClientID == other.OAuthClientID && im.Username == other.Username
}

// GetIMAP returns the IMAP server owned by the given user.
func GetIMAP(uid int64) ([]IMAP, error) {
	im := []IMAP{}
	err := db.Where("user_id=?", uid).Find(&im).Error

	if err != nil {
		log.Error(err)
		return im, err
	}
	for i := range im {
		if err := im[i].decrypt(); err != nil {
			log.Error(err)
			return im, err
		}
	}
	return im, nil
}

// PostIMAP updates IMAP settings for a user in the database.
func PostIMAP(im *IMAP, uid int64) error {
	// Saving replaces the row. What the client cannot send again is carried
	// over from the previous one: the client secret when left empty, and the
	// connected account as long as it is still the same application and
	// mailbox. Anything else has to be connected again.
	im.OAuthRefreshToken, im.OAuthAccessToken, im.OAuthTokenExpiry = "", "", nil
	im.ConsecutiveLoginErrors, im.LastLoginError = 0, ""
	if previous, err := GetIMAP(uid); err == nil && len(previous) > 0 {
		old := previous[0]
		if im.AuthType == IMAPAuthTypeOAuth2 && im.OAuthClientSecret == "" &&
			im.OAuthProvider == old.OAuthProvider && im.OAuthClientID == old.OAuthClientID {
			im.OAuthClientSecret = old.OAuthClientSecret
		}
		if im.sameOAuthAccount(&old) && im.OAuthClientSecret == old.OAuthClientSecret {
			im.OAuthRefreshToken, im.OAuthAccessToken, im.OAuthTokenExpiry =
				old.OAuthRefreshToken, old.OAuthAccessToken, old.OAuthTokenExpiry
		}
		im.NonCampaignEmailsCount = old.NonCampaignEmailsCount
	}
	err := im.Validate()
	if err != nil {
		log.Error(err)
		return err
	}

	// Delete old entry. TODO: Save settings and if fails to Save below replace with original
	err = DeleteIMAP(uid)
	if err != nil {
		log.Error(err)
		return err
	}

	// Insert new settings into the DB, encrypting credentials at rest and
	// restoring the plaintext on im afterwards (im.Password is referenced
	// again by the IMAP monitor right after this call returns).
	plainUsername, plainPassword, plainSecret := im.Username, im.Password, im.OAuthClientSecret
	encUsername, err := crypto.Encrypt(plainUsername)
	if err != nil {
		return err
	}
	encPassword, err := crypto.Encrypt(plainPassword)
	if err != nil {
		return err
	}
	encSecret, err := crypto.Encrypt(plainSecret)
	if err != nil {
		return err
	}
	im.Username, im.Password, im.OAuthClientSecret = encUsername, encPassword, encSecret
	err = db.Create(im).Error
	im.Username, im.Password, im.OAuthClientSecret = plainUsername, plainPassword, plainSecret
	im.OAuthConnected = im.OAuthRefreshToken != ""
	im.OAuthClientSecretSet = plainSecret != ""
	if err != nil {
		log.Error("Unable to save to database: ", err.Error())
	}
	return err
}

// DeleteIMAP deletes the existing IMAP in the database.
func DeleteIMAP(uid int64) error {
	err := db.Where("user_id=?", uid).Delete(&IMAP{}).Error
	if err != nil {
		log.Error(err)
	}
	return err
}

// SuccessfulLogin records a successful IMAP login and clears the record of
// earlier failures.
func SuccessfulLogin(im *IMAP) error {
	err := db.Model(&IMAP{}).Where("user_id = ?", im.UserId).Updates(map[string]interface{}{
		"last_login":               time.Now().UTC(),
		"consecutive_login_errors": 0,
		"last_login_error":         "",
	}).Error
	if err != nil {
		log.Error("Unable to update database: ", err.Error())
	}
	return err
}

// maxLoginErrorLength keeps a stored error message inside its column.
const maxLoginErrorLength = 250

// RecordLoginError records a failed IMAP login: one more consecutive
// failure, and its message for the settings page. Ported from Gophish-NG.
func RecordLoginError(im *IMAP, loginErr error) error {
	msg := loginErr.Error()
	if len(msg) > maxLoginErrorLength {
		msg = msg[:maxLoginErrorLength]
	}
	err := db.Model(&IMAP{}).Where("user_id = ?", im.UserId).Updates(map[string]interface{}{
		"consecutive_login_errors": gorm.Expr("consecutive_login_errors + 1"),
		"last_login_error":         msg,
	}).Error
	if err != nil {
		log.Error("Unable to update database: ", err.Error())
	}
	return err
}

// IncrementNonCampaignEmails adds n to the number of reported emails that
// did not belong to a campaign.
func IncrementNonCampaignEmails(im *IMAP, n uint32) error {
	if n == 0 {
		return nil
	}
	err := db.Model(&IMAP{}).Where("user_id = ?", im.UserId).
		Update("non_campaign_emails_count", gorm.Expr("non_campaign_emails_count + ?", n)).Error
	if err != nil {
		log.Error("Unable to update database: ", err.Error())
	}
	return err
}
