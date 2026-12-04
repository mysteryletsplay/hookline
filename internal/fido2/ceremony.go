package fido2

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/hookline/hookline/internal/auth"
)

// CeremonyLifetime is how long the browser has to answer a challenge.
const CeremonyLifetime = 5 * time.Minute

// maxCeremonies bounds the store, so that started and abandoned ceremonies
// cannot grow it without limit.
const maxCeremonies = 10000

// The kinds of ceremony.
const (
	// KindLogin: the second step of a login with a registered key.
	KindLogin = "login"
	// KindLoginRegistration: a login that must register its first key.
	KindLoginRegistration = "register"
	// KindRegistration: a signed-in user adds a key.
	KindRegistration = "add"
)

// Ceremony is a started WebAuthn ceremony waiting for the browser's
// answer. It lives on the server only; the browser gets a random token.
type Ceremony struct {
	Kind    string
	UserID  int64
	Session webauthn.SessionData
	// NewPasswordHash is set when the login also changes the password. It
	// is applied only once the second step has succeeded.
	NewPasswordHash string
	expires         time.Time
}

// Store keeps running ceremonies in memory. Each can be taken once.
type Store struct {
	mu    sync.Mutex
	items map[string]Ceremony
	now   func() time.Time
}

// NewStore returns an empty ceremony store.
func NewStore() *Store {
	return &Store{items: map[string]Ceremony{}, now: time.Now}
}

func storeKey(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// Put stores a ceremony and returns the token that takes it out again.
func (s *Store) Put(c Ceremony) string {
	token := auth.GenerateSecureKey(auth.APIKeyLength)
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	for k, item := range s.items {
		if !item.expires.After(now) {
			delete(s.items, k)
		}
	}
	// Under a flood the oldest ceremonies make room.
	for len(s.items) >= maxCeremonies {
		oldest, first := "", time.Time{}
		for k, item := range s.items {
			if oldest == "" || item.expires.Before(first) {
				oldest, first = k, item.expires
			}
		}
		delete(s.items, oldest)
	}
	c.expires = now.Add(CeremonyLifetime)
	s.items[storeKey(token)] = c
	return token
}

// Take removes and returns the ceremony of a token. A token works once: a
// second call, a call after the lifetime or an unknown token returns false.
func (s *Store) Take(token string) (Ceremony, bool) {
	if token == "" {
		return Ceremony{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	key := storeKey(token)
	c, ok := s.items[key]
	if !ok {
		return Ceremony{}, false
	}
	delete(s.items, key)
	if !c.expires.After(s.now()) {
		return Ceremony{}, false
	}
	return c, true
}

// SetClockForTesting replaces the clock of the store.
func (s *Store) SetClockForTesting(now func() time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.now = now
}
