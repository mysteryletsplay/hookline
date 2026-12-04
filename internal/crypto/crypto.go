// Package crypto provides at-rest encryption for sensitive fields (SMTP/IMAP
// credentials, captured target data) stored in HookLine's database.
//
// Encryption is opt-in: it activates only when HOOKLINE_ENCRYPTION_KEY is set
// to a base64-encoded 32-byte key (see GenerateKey). When unset, Encrypt and
// Decrypt are no-ops, so existing unencrypted installs keep working.
//
// Ciphertext is stored as a versioned, self-identifying string:
//
//	ENC:v1:<base64(nonce || ciphertext || tag)>
//
// The version prefix lets a later algorithm change coexist with old
// ciphertext, and lets Decrypt/IsEncrypted tell encrypted values apart from
// plaintext — which is what makes mixed plaintext/encrypted rows (e.g.
// during a backfill migration) safe to read.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"os"
	"strings"
	"sync"
)

// KeyEnvVar is the environment variable holding the base64-encoded 32-byte
// AES-256 key. Generate one with GenerateKey.
const KeyEnvVar = "HOOKLINE_ENCRYPTION_KEY"

// Prefix identifies a ciphertext value and its format version.
const Prefix = "ENC:v1:"

// ErrNoKey is returned by Decrypt when asked to decrypt a value but no
// encryption key is configured.
var ErrNoKey = errors.New("crypto: encrypted value found but " + KeyEnvVar + " is not set")

// ErrInvalidKey is returned when HOOKLINE_ENCRYPTION_KEY is set but isn't a
// valid base64-encoded 32-byte key.
var ErrInvalidKey = errors.New("crypto: " + KeyEnvVar + " must be a base64-encoded 32-byte (AES-256) key")

var (
	keyOnce sync.Once
	key     []byte
	keyErr  error
)

// loadKey reads and validates the key from the environment, once.
func loadKey() ([]byte, error) {
	keyOnce.Do(func() {
		raw := os.Getenv(KeyEnvVar)
		if raw == "" {
			return
		}
		k, err := base64.StdEncoding.DecodeString(raw)
		if err != nil {
			keyErr = ErrInvalidKey
			return
		}
		if len(k) != 32 {
			keyErr = ErrInvalidKey
			return
		}
		key = k
	})
	return key, keyErr
}

// Validate returns ErrInvalidKey if HOOKLINE_ENCRYPTION_KEY is set but
// unusable. An unset key is valid: it means encryption is off. Call this
// once at startup so a typo in the key stops the process instead of
// silently failing every later write.
func Validate() error {
	_, err := loadKey()
	return err
}

// Enabled reports whether a valid encryption key is configured. Callers can
// use this to warn operators that existing sensitive data remains in
// plaintext until a key is set.
func Enabled() bool {
	k, err := loadKey()
	return err == nil && k != nil
}

// IsEncrypted reports whether value is a HookLine ciphertext (any version),
// as opposed to plaintext.
func IsEncrypted(value string) bool {
	return strings.HasPrefix(value, Prefix)
}

// GenerateKey returns a new random base64-encoded 32-byte AES-256 key,
// suitable for HOOKLINE_ENCRYPTION_KEY.
func GenerateKey() (string, error) {
	k := make([]byte, 32)
	if _, err := rand.Read(k); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(k), nil
}

// Encrypt encrypts plaintext and returns a versioned, base64-encoded
// ciphertext string prefixed with Prefix.
//
// If no key is configured (Enabled() is false), Encrypt returns the input
// unchanged — this is what makes encryption opt-in. An empty string and an
// already-encrypted value are also returned unchanged (encrypting an empty
// secret is pointless, and re-encrypting ciphertext would make it
// undecryptable after a redundant round trip such as a client echoing back
// a value it was never asked to change).
func Encrypt(plaintext string) (string, error) {
	if plaintext == "" || IsEncrypted(plaintext) {
		return plaintext, nil
	}
	k, err := loadKey()
	if err != nil {
		return "", err
	}
	if k == nil {
		return plaintext, nil
	}
	block, err := aes.NewCipher(k)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return Prefix + base64.StdEncoding.EncodeToString(sealed), nil
}

// Decrypt decrypts a value produced by Encrypt. If value isn't recognized as
// ciphertext (no Prefix), it's returned unchanged — this is what lets
// plaintext rows written before a key was configured keep reading
// correctly. If value IS ciphertext but no key is configured, or the key is
// wrong, Decrypt returns ErrNoKey/an authentication error so callers never
// silently treat garbled bytes as a secret.
func Decrypt(value string) (string, error) {
	if !IsEncrypted(value) {
		return value, nil
	}
	k, err := loadKey()
	if err != nil {
		return "", err
	}
	if k == nil {
		return "", ErrNoKey
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(value, Prefix))
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(k)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	ns := gcm.NonceSize()
	if len(raw) < ns {
		return "", errors.New("crypto: ciphertext too short")
	}
	nonce, sealed := raw[:ns], raw[ns:]
	plaintext, err := gcm.Open(nil, nonce, sealed, nil)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

// resetForTesting clears the cached key so tests can exercise different
// HOOKLINE_ENCRYPTION_KEY values. Only used from crypto_test.go.
func resetForTesting() {
	keyOnce = sync.Once{}
	key = nil
	keyErr = nil
}

// SetKeyForTesting sets HOOKLINE_ENCRYPTION_KEY to key and clears this
// package's cached key so the new value takes effect immediately. It
// returns a restore func that puts the previous value back (call it via
// t.Cleanup, a gocheck TearDownTest, or a plain defer). It's exported so
// other packages' tests (e.g. internal/models, which uses gocheck rather
// than testing.T) can exercise encrypted and unencrypted code paths
// in-process.
func SetKeyForTesting(key string) (restore func()) {
	prev, had := os.LookupEnv(KeyEnvVar)
	if key == "" {
		_ = os.Unsetenv(KeyEnvVar)
	} else {
		_ = os.Setenv(KeyEnvVar, key)
	}
	resetForTesting()
	return func() {
		if had {
			_ = os.Setenv(KeyEnvVar, prev)
		} else {
			_ = os.Unsetenv(KeyEnvVar)
		}
		resetForTesting()
	}
}
