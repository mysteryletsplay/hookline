package models

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/hookline/hookline/internal/auth"
)

// SessionLifetime is how long a login in the web interface lasts.
const SessionLifetime = 12 * time.Hour

// ErrSessionNotFound is returned for an unknown or expired session token.
var ErrSessionNotFound = errors.New("Session not found or expired")

// AuthSession is a login in the web interface. The browser holds the
// token; the database only its SHA-256, so a copy of the database does not
// let anybody sign in.
type AuthSession struct {
	Id          int64     `json:"-"`
	UserId      int64     `json:"-"`
	TokenHash   string    `json:"-"`
	CreatedDate time.Time `json:"created_date"`
	ExpiresDate time.Time `json:"expires_date"`
}

// TableName specifies the database table name for gorm.
func (s *AuthSession) TableName() string {
	return "auth_sessions"
}

func hashSessionToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// CreateSession starts a session for the user and returns its token. Expired
// sessions of anybody are removed on the way.
func CreateSession(userID int64) (string, AuthSession, error) {
	now := time.Now().UTC()
	if err := db.Where("expires_date < ?", now).Delete(&AuthSession{}).Error; err != nil {
		return "", AuthSession{}, err
	}
	token := auth.GenerateSecureKey(auth.APIKeyLength)
	s := AuthSession{UserId: userID, TokenHash: hashSessionToken(token), CreatedDate: now, ExpiresDate: now.Add(SessionLifetime)}
	return token, s, db.Create(&s).Error
}

// GetUserBySessionToken returns the user a valid session token belongs to.
func GetUserBySessionToken(token string) (User, error) {
	if token == "" {
		return User{}, ErrSessionNotFound
	}
	s := AuthSession{}
	if err := db.Where("token_hash=?", hashSessionToken(token)).First(&s).Error; err != nil {
		return User{}, ErrSessionNotFound
	}
	if !s.ExpiresDate.After(time.Now().UTC()) {
		_ = db.Where("id=?", s.Id).Delete(&AuthSession{}).Error
		return User{}, ErrSessionNotFound
	}
	return GetUser(s.UserId)
}

// DeleteSession ends the session with the given token.
func DeleteSession(token string) error {
	return db.Where("token_hash=?", hashSessionToken(token)).Delete(&AuthSession{}).Error
}

// DeleteUserSessions ends every session of the user.
func DeleteUserSessions(userID int64) error {
	return db.Where("user_id=?", userID).Delete(&AuthSession{}).Error
}

// ExpireSessionForTesting moves the expiry of a session into the past.
func ExpireSessionForTesting(token string) error {
	return db.Model(&AuthSession{}).Where("token_hash=?", hashSessionToken(token)).
		Update("expires_date", time.Now().UTC().Add(-time.Minute)).Error
}
