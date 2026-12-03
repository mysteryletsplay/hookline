package fido2

import (
	"errors"
	"testing"
	"time"

	"github.com/hookline/hookline/internal/config"
	"github.com/hookline/hookline/internal/fido2/fido2test"
	"github.com/hookline/hookline/internal/models"
)

const (
	testRPID   = "hookline.test"
	testOrigin = "https://hookline.test"
)

func setup(t *testing.T, conf *config.WebAuthn) {
	t.Helper()
	if err := Setup(conf); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = Setup(nil) })
}

func TestSetup(t *testing.T) {
	setup(t, nil)
	if Enabled() {
		t.Fatal("enabled without a configuration")
	}
	if _, _, err := BeginLogin(models.User{Id: 1}, nil); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("expected ErrNotConfigured, got %v", err)
	}
	// Only the Super Admin flag: still no relying party.
	yes := true
	setup(t, &config.WebAuthn{RequiredForSuperAdmin: &yes})
	if Enabled() {
		t.Fatal("enabled without an rp_id")
	}
	if err := Setup(&config.WebAuthn{RPOrigins: []string{testOrigin}}); err == nil {
		t.Fatal("origins without an rp_id were accepted")
	}
	if err := Setup(&config.WebAuthn{RPID: "https://not a domain"}); err == nil {
		t.Fatal("an invalid rp_id was accepted")
	}
	// The origin defaults to https://<rp_id>.
	setup(t, &config.WebAuthn{RPID: testRPID})
	if !Enabled() || RPID() != testRPID {
		t.Fatalf("expected %s to be enabled, got %q", testRPID, RPID())
	}
	if got := party().Config.RPOrigins; len(got) != 1 || got[0] != testOrigin {
		t.Fatalf("unexpected default origins: %v", got)
	}
}

func TestRequired(t *testing.T) {
	yes, no := true, false
	plain := models.User{Role: models.Role{Slug: models.RoleUser}}
	inStrictOrg := models.User{Role: models.Role{Slug: models.RoleUser}, Organization: models.Organization{RequireFIDO2: true}}
	super := models.User{Role: models.Role{Slug: models.RoleSuperAdmin}}
	cases := []struct {
		name       string
		flag       *bool
		user       models.User
		registered int
		want       bool
	}{
		{"user, no policy", nil, plain, 0, false},
		{"user with a key, no policy", nil, plain, 2, false},
		{"organization requires it", nil, inStrictOrg, 0, true},
		{"the super admin flag does not touch other roles", &yes, plain, 0, false},
		{"super admin, unset, no key", nil, super, 0, false},
		{"super admin, unset, has a key", nil, super, 1, true},
		{"super admin, required", &yes, super, 0, true},
		{"super admin, not required", &no, super, 1, false},
	}
	for _, c := range cases {
		setup(t, &config.WebAuthn{RPID: testRPID, RequiredForSuperAdmin: c.flag})
		if got := Required(c.user, c.registered); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

// A full round with a simulated key: register, sign in, and the checks
// that must refuse a login.
func TestCeremonies(t *testing.T) {
	setup(t, &config.WebAuthn{RPID: testRPID, RPOrigins: []string{testOrigin}})
	u := models.User{Id: 7, Username: "alice"}
	key := fido2test.NewKey(testRPID, testOrigin)

	creation, session, err := BeginRegistration(u, nil)
	if err != nil {
		t.Fatal(err)
	}
	if creation.Response.Attestation != "none" || creation.Response.AuthenticatorSelection.UserVerification != "preferred" {
		t.Fatalf("unexpected registration options: %+v", creation.Response)
	}
	answer, err := key.Create(creation)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := FinishRegistration(u, nil, *session, answer)
	if err != nil {
		t.Fatalf("registration failed: %s", Detail(err))
	}
	if stored.UserId != u.Id || stored.CredentialID != key.CredentialID() || len(stored.PublicKey) == 0 || stored.AttestationType != "none" || stored.Transports != "usb" {
		t.Fatalf("unexpected credential: %+v", stored)
	}
	// The same answer does not fit another challenge.
	_, other, _ := BeginRegistration(u, nil)
	if _, err := FinishRegistration(u, nil, *other, answer); err == nil {
		t.Fatal("an answer to another challenge was accepted")
	}
	// A registered key is excluded from a second registration.
	again, _, err := BeginRegistration(u, []models.WebAuthnCredential{stored})
	if err != nil || len(again.Response.CredentialExcludeList) != 1 {
		t.Fatalf("expected the key to be excluded: %v %+v", err, again)
	}

	login := func(k *fido2test.Key, as models.User, keys []models.WebAuthnCredential) (models.WebAuthnCredential, error) {
		t.Helper()
		assertion, session, err := BeginLogin(as, keys)
		if err != nil {
			t.Fatal(err)
		}
		if assertion.Response.UserVerification != "preferred" {
			t.Fatalf("unexpected user verification: %q", assertion.Response.UserVerification)
		}
		answer, err := k.Get(assertion)
		if err != nil {
			t.Fatal(err)
		}
		return FinishLogin(as, keys, *session, answer)
	}
	keys := []models.WebAuthnCredential{stored}
	used, err := login(key, u, keys)
	if err != nil {
		t.Fatalf("login failed: %s", Detail(err))
	}
	if used.SignCount != 1 {
		t.Fatalf("expected the counter to be 1, got %d", used.SignCount)
	}
	keys[0] = used

	// A copy of the key that is behind the counter.
	key.SignCount = 0
	if clone, err := login(key, u, keys); !errors.Is(err, ErrCloneDetected) || clone.CredentialID != stored.CredentialID {
		t.Fatalf("expected a clone to be detected, got %v", err)
	}
	key.SignCount = 5

	// Another key, the same key on another site, and another user's key.
	if _, err := login(fido2test.NewKey(testRPID, testOrigin), u, keys); err == nil {
		t.Fatal("an unregistered key was accepted")
	}
	phished := *key
	phished.Origin = "https://hookline.test.evil.example"
	if _, err := login(&phished, u, keys); err == nil {
		t.Fatal("an assertion made for another origin was accepted")
	}
	elsewhere := *key
	elsewhere.RPID = "evil.example"
	if _, err := login(&elsewhere, u, keys); err == nil {
		t.Fatal("an assertion made for another relying party was accepted")
	}
}

func TestStore(t *testing.T) {
	s := NewStore()
	now := time.Now()
	s.SetClockForTesting(func() time.Time { return now })

	token := s.Put(Ceremony{Kind: KindLogin, UserID: 3})
	if _, ok := s.Take("not-the-token"); ok {
		t.Fatal("an unknown token was accepted")
	}
	if _, ok := s.Take(""); ok {
		t.Fatal("an empty token was accepted")
	}
	c, ok := s.Take(token)
	if !ok || c.UserID != 3 || c.Kind != KindLogin {
		t.Fatalf("unexpected ceremony: %+v %v", c, ok)
	}
	if _, ok := s.Take(token); ok {
		t.Fatal("a token was accepted twice")
	}

	expired := s.Put(Ceremony{Kind: KindLogin, UserID: 4})
	now = now.Add(CeremonyLifetime + time.Second)
	if _, ok := s.Take(expired); ok {
		t.Fatal("an expired token was accepted")
	}
	// Putting sweeps what has expired.
	s.Put(Ceremony{UserID: 5})
	now = now.Add(CeremonyLifetime + time.Second)
	s.Put(Ceremony{UserID: 6})
	if len(s.items) != 1 {
		t.Fatalf("expected expired ceremonies to be removed, have %d", len(s.items))
	}
}
