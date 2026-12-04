package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/hookline/hookline/internal/audit"
	"github.com/hookline/hookline/internal/config"
	"github.com/hookline/hookline/internal/models"
)

// `hookline reset-webauthn --user` removes the keys and sessions of that
// user only, and leaves a trace in the audit log.
func TestResetWebAuthn(t *testing.T) {
	conf := &config.Config{DBName: "sqlite3", DBPath: ":memory:", MigrationsPath: "../../db/db_sqlite3/migrations/"}
	if err := models.Setup(conf); err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	t.Cleanup(audit.SetWriter(&log))

	admin, err := models.GetUser(1)
	if err != nil {
		t.Fatal(err)
	}
	role, _ := models.GetRoleBySlug(models.RoleUser)
	other := models.User{Username: "other", ApiKey: "other-key", Role: role, RoleID: role.ID, OrganizationId: admin.OrganizationId}
	if err := models.PutUser(&other); err != nil {
		t.Fatal(err)
	}
	for i, owner := range []int64{admin.Id, admin.Id, other.Id} {
		c := models.WebAuthnCredential{UserId: owner, CredentialID: string(rune('a' + i)), PublicKey: []byte{1}}
		if err := models.PostWebAuthnCredential(&c); err != nil {
			t.Fatal(err)
		}
	}
	adminSession, _, _ := models.CreateSession(admin.Id)
	otherSession, _, _ := models.CreateSession(other.Id)

	if _, err := resetWebAuthn("nobody"); err == nil {
		t.Fatal("expected an error for an unknown user")
	}
	removed, err := resetWebAuthn(admin.Username)
	if err != nil || removed != 2 {
		t.Fatalf("expected 2 keys to be removed, got %d (%v)", removed, err)
	}
	if n, _ := models.CountWebAuthnCredentials(admin.Id); n != 0 {
		t.Fatalf("%d keys left", n)
	}
	if n, _ := models.CountWebAuthnCredentials(other.Id); n != 1 {
		t.Fatalf("the keys of another user were touched: %d left", n)
	}
	if _, err := models.GetUserBySessionToken(adminSession); err == nil {
		t.Fatal("the session of the user survived the reset")
	}
	if _, err := models.GetUserBySessionToken(otherSession); err != nil {
		t.Fatal("the session of another user was ended")
	}
	entry := log.String()
	for _, want := range []string{`"event":"webauthn_reset"`, `"username":"cli"`, `"credentials_removed":2`, `"via":"cli"`} {
		if !strings.Contains(entry, want) {
			t.Fatalf("audit log lacks %s: %s", want, entry)
		}
	}
	if strings.Count(entry, "\n") != 1 {
		t.Fatalf("expected one audit entry: %s", entry)
	}
}
