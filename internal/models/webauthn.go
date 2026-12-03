package models

import (
	"errors"
	"strings"
	"time"
)

// MaxWebAuthnCredentialNameLength bounds the name a user gives a key.
const MaxWebAuthnCredentialNameLength = 64

// MaxWebAuthnCredentialsPerUser bounds how many keys one user registers.
const MaxWebAuthnCredentialsPerUser = 10

// DefaultWebAuthnCredentialName is used when a key is registered unnamed.
const DefaultWebAuthnCredentialName = "Security key"

// ErrWebAuthnCredentialExists is returned when a key is registered twice.
var ErrWebAuthnCredentialExists = errors.New("This security key is already registered")

// ErrWebAuthnCredentialNameTooLong is returned for a name over the limit.
var ErrWebAuthnCredentialNameTooLong = errors.New("The name of a security key can be at most 64 characters long")

// ErrTooManyWebAuthnCredentials is returned at the per-user limit.
var ErrTooManyWebAuthnCredentials = errors.New("No more than 10 security keys can be registered per user")

// WebAuthnCredential is one FIDO2 security key (or passkey) of a user. A
// user can have several. It holds no secret: PublicKey is the public half
// of the key pair that never leaves the authenticator.
type WebAuthnCredential struct {
	Id     int64 `json:"id"`
	UserId int64 `json:"-"`
	// CredentialID is the base64url form of the id the authenticator chose.
	CredentialID string `json:"-" gorm:"column:credential_id"`
	// PublicKey is the COSE encoded public key.
	PublicKey []byte `json:"-"`
	// SignCount is the signature counter last seen from the authenticator.
	SignCount       int64     `json:"-"`
	AAGUID          string    `json:"aaguid" gorm:"column:aaguid"`
	Transports      string    `json:"transports"`
	AttestationType string    `json:"-"`
	BackupEligible  bool      `json:"backup_eligible"`
	BackupState     bool      `json:"-"`
	UserVerified    bool      `json:"-"`
	Name            string    `json:"name"`
	CreatedDate     time.Time `json:"created_date"`
	LastUsedDate    time.Time `json:"last_used_date"`
}

// TableName specifies the database table name for gorm.
func (c *WebAuthnCredential) TableName() string {
	return "webauthn_credentials"
}

// cleanWebAuthnCredentialName trims a name and falls back to the default.
func cleanWebAuthnCredentialName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return DefaultWebAuthnCredentialName, nil
	}
	if len([]rune(name)) > MaxWebAuthnCredentialNameLength {
		return "", ErrWebAuthnCredentialNameTooLong
	}
	return name, nil
}

// GetWebAuthnCredentials returns the keys of a user, oldest first.
func GetWebAuthnCredentials(userID int64) ([]WebAuthnCredential, error) {
	cs := []WebAuthnCredential{}
	err := db.Where("user_id=?", userID).Order("id asc").Find(&cs).Error
	return cs, err
}

// CountWebAuthnCredentials returns how many keys a user has registered.
func CountWebAuthnCredentials(userID int64) (int, error) {
	var n int64
	err := db.Model(&WebAuthnCredential{}).Where("user_id=?", userID).Count(&n).Error
	return int(n), err
}

// WebAuthnCredentialCounts returns the number of keys per user id, for the
// users that have any.
func WebAuthnCredentialCounts() (map[int64]int, error) {
	rows := []struct {
		UserId int64
		N      int
	}{}
	err := db.Model(&WebAuthnCredential{}).Select("user_id, COUNT(*) AS n").Group("user_id").Scan(&rows).Error
	counts := map[int64]int{}
	for _, r := range rows {
		counts[r.UserId] = r.N
	}
	return counts, err
}

// PostWebAuthnCredential stores a newly registered key.
func PostWebAuthnCredential(c *WebAuthnCredential) error {
	name, err := cleanWebAuthnCredentialName(c.Name)
	if err != nil {
		return err
	}
	c.Name = name
	n, err := CountWebAuthnCredentials(c.UserId)
	if err != nil {
		return err
	}
	if n >= MaxWebAuthnCredentialsPerUser {
		return ErrTooManyWebAuthnCredentials
	}
	var existing int64
	if err := db.Model(&WebAuthnCredential{}).Where("credential_id=?", c.CredentialID).Count(&existing).Error; err != nil {
		return err
	}
	if existing > 0 {
		return ErrWebAuthnCredentialExists
	}
	c.Id = 0
	c.CreatedDate = time.Now().UTC()
	return db.Create(c).Error
}

// RenameWebAuthnCredential renames a key of the user.
func RenameWebAuthnCredential(id, userID int64, name string) (WebAuthnCredential, error) {
	c := WebAuthnCredential{}
	name, err := cleanWebAuthnCredentialName(name)
	if err != nil {
		return c, err
	}
	if err := db.Where("id=? AND user_id=?", id, userID).First(&c).Error; err != nil {
		return c, err
	}
	c.Name = name
	return c, db.Model(&WebAuthnCredential{}).Where("id=?", c.Id).Update("name", name).Error
}

// GetWebAuthnCredential returns one key of the user.
func GetWebAuthnCredential(id, userID int64) (WebAuthnCredential, error) {
	c := WebAuthnCredential{}
	err := db.Where("id=? AND user_id=?", id, userID).First(&c).Error
	return c, err
}

// DeleteWebAuthnCredential removes one key of the user.
func DeleteWebAuthnCredential(id, userID int64) error {
	return db.Where("id=? AND user_id=?", id, userID).Delete(&WebAuthnCredential{}).Error
}

// DeleteWebAuthnCredentials removes every key of the user and reports how
// many there were.
func DeleteWebAuthnCredentials(userID int64) (int, error) {
	res := db.Where("user_id=?", userID).Delete(&WebAuthnCredential{})
	return int(res.RowsAffected), res.Error
}

// RecordWebAuthnCredentialUse stores what a successful login changed on a
// key: its signature counter, backup state and the time.
func RecordWebAuthnCredentialUse(c *WebAuthnCredential) error {
	c.LastUsedDate = time.Now().UTC()
	return db.Model(&WebAuthnCredential{}).Where("id=?", c.Id).Updates(map[string]interface{}{
		"sign_count":     c.SignCount,
		"backup_state":   c.BackupState,
		"user_verified":  c.UserVerified,
		"last_used_date": c.LastUsedDate,
	}).Error
}
