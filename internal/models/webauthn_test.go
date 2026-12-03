package models

import (
	"strings"

	"gopkg.in/check.v1"
)

func (s *ModelsSuite) TestWebAuthnCredentials(c *check.C) {
	first := WebAuthnCredential{UserId: 1, CredentialID: "cred-1", PublicKey: []byte{1, 2, 3}, Name: "  Desk  "}
	c.Assert(PostWebAuthnCredential(&first), check.IsNil)
	c.Assert(first.Name, check.Equals, "Desk")
	c.Assert(first.CreatedDate.IsZero(), check.Equals, false)

	// The same credential cannot be registered twice, for anybody.
	c.Assert(PostWebAuthnCredential(&WebAuthnCredential{UserId: 1, CredentialID: "cred-1", PublicKey: []byte{1}}), check.Equals, ErrWebAuthnCredentialExists)
	c.Assert(PostWebAuthnCredential(&WebAuthnCredential{UserId: 2, CredentialID: "cred-1", PublicKey: []byte{1}}), check.Equals, ErrWebAuthnCredentialExists)
	c.Assert(PostWebAuthnCredential(&WebAuthnCredential{UserId: 1, CredentialID: "x", PublicKey: []byte{1}, Name: strings.Repeat("n", 65)}), check.Equals, ErrWebAuthnCredentialNameTooLong)

	unnamed := WebAuthnCredential{UserId: 1, CredentialID: "cred-2", PublicKey: []byte{4}}
	c.Assert(PostWebAuthnCredential(&unnamed), check.IsNil)
	c.Assert(unnamed.Name, check.Equals, DefaultWebAuthnCredentialName)
	foreign := WebAuthnCredential{UserId: 2, CredentialID: "cred-3", PublicKey: []byte{5}}
	c.Assert(PostWebAuthnCredential(&foreign), check.IsNil)

	mine, err := GetWebAuthnCredentials(1)
	c.Assert(err, check.IsNil)
	c.Assert(mine, check.HasLen, 2)
	c.Assert(mine[0].PublicKey, check.DeepEquals, []byte{1, 2, 3})
	counts, err := WebAuthnCredentialCounts()
	c.Assert(err, check.IsNil)
	c.Assert(counts, check.DeepEquals, map[int64]int{1: 2, 2: 1})

	// Every change is tied to the owner of the key.
	_, err = RenameWebAuthnCredential(foreign.Id, 1, "stolen")
	c.Assert(err, check.NotNil)
	_, err = GetWebAuthnCredential(foreign.Id, 1)
	c.Assert(err, check.NotNil)
	c.Assert(DeleteWebAuthnCredential(foreign.Id, 1), check.IsNil)
	n, _ := CountWebAuthnCredentials(2)
	c.Assert(n, check.Equals, 1)
	renamed, err := RenameWebAuthnCredential(first.Id, 1, "Laptop")
	c.Assert(err, check.IsNil)
	c.Assert(renamed.Name, check.Equals, "Laptop")

	first.SignCount, first.BackupState = 9, true
	c.Assert(RecordWebAuthnCredentialUse(&first), check.IsNil)
	stored, _ := GetWebAuthnCredential(first.Id, 1)
	c.Assert(stored.SignCount, check.Equals, int64(9))
	c.Assert(stored.Name, check.Equals, "Laptop")
	c.Assert(stored.LastUsedDate.IsZero(), check.Equals, false)

	// The limit per user.
	for i := 2; i < MaxWebAuthnCredentialsPerUser; i++ {
		c.Assert(PostWebAuthnCredential(&WebAuthnCredential{UserId: 1, CredentialID: "more-" + string(rune('a'+i)), PublicKey: []byte{1}}), check.IsNil)
	}
	c.Assert(PostWebAuthnCredential(&WebAuthnCredential{UserId: 1, CredentialID: "one-too-many", PublicKey: []byte{1}}), check.Equals, ErrTooManyWebAuthnCredentials)

	removed, err := DeleteWebAuthnCredentials(1)
	c.Assert(err, check.IsNil)
	c.Assert(removed, check.Equals, MaxWebAuthnCredentialsPerUser)
	n, _ = CountWebAuthnCredentials(2)
	c.Assert(n, check.Equals, 1)
}

func (s *ModelsSuite) TestSessions(c *check.C) {
	token, session, err := CreateSession(1)
	c.Assert(err, check.IsNil)
	c.Assert(len(token) >= 32, check.Equals, true)
	// Only the hash of the token is stored.
	c.Assert(session.TokenHash, check.Not(check.Equals), token)
	var raw int64
	db.Model(&AuthSession{}).Where("token_hash=?", token).Count(&raw)
	c.Assert(raw, check.Equals, int64(0))

	u, err := GetUserBySessionToken(token)
	c.Assert(err, check.IsNil)
	c.Assert(u.Id, check.Equals, int64(1))
	c.Assert(u.Role.Slug, check.Not(check.Equals), "")
	_, err = GetUserBySessionToken("")
	c.Assert(err, check.Equals, ErrSessionNotFound)
	_, err = GetUserBySessionToken(token + "x")
	c.Assert(err, check.Equals, ErrSessionNotFound)
	// The API key of a user is not a session.
	_, err = GetUserBySessionToken(u.ApiKey)
	c.Assert(err, check.Equals, ErrSessionNotFound)

	c.Assert(ExpireSessionForTesting(token), check.IsNil)
	_, err = GetUserBySessionToken(token)
	c.Assert(err, check.Equals, ErrSessionNotFound)

	a, _, _ := CreateSession(1)
	b, _, _ := CreateSession(1)
	c.Assert(DeleteSession(a), check.IsNil)
	_, err = GetUserBySessionToken(a)
	c.Assert(err, check.Equals, ErrSessionNotFound)
	_, err = GetUserBySessionToken(b)
	c.Assert(err, check.IsNil)
	c.Assert(DeleteUserSessions(1), check.IsNil)
	_, err = GetUserBySessionToken(b)
	c.Assert(err, check.Equals, ErrSessionNotFound)
}

func (s *ModelsSuite) TestOrganizationSecurity(c *check.C) {
	a := Organization{Name: "Sec A"}
	b := Organization{Name: "Sec B"}
	c.Assert(PostOrganization(&a), check.IsNil)
	c.Assert(PostOrganization(&b), check.IsNil)
	updated, err := SetOrganizationSecurity(a.Id, true, true)
	c.Assert(err, check.IsNil)
	c.Assert(updated.RequireFIDO2 && updated.APIKeysDisabled, check.Equals, true)
	other, _ := GetOrganization(b.Id)
	c.Assert(other.RequireFIDO2 || other.APIKeysDisabled, check.Equals, false)

	// Renaming an organization keeps its policy.
	updated.Name = "Sec A renamed"
	c.Assert(PutOrganization(&updated), check.IsNil)
	stored, _ := GetOrganization(a.Id)
	c.Assert(stored.RequireFIDO2 && stored.APIKeysDisabled, check.Equals, true)

	// Saving a user does not write their organization back.
	role, _ := GetRoleBySlug(RoleUser)
	u := User{Username: "sec-user", ApiKey: "sec-key", Role: role, RoleID: role.ID, OrganizationId: a.Id}
	c.Assert(PutUser(&u), check.IsNil)
	loaded, _ := GetUser(u.Id)
	c.Assert(loaded.Organization.RequireFIDO2, check.Equals, true)
	_, err = SetOrganizationSecurity(a.Id, false, false)
	c.Assert(err, check.IsNil)
	loaded.LastLogin = loaded.LastLogin.AddDate(0, 0, 1)
	c.Assert(PutUser(&loaded), check.IsNil)
	stored, _ = GetOrganization(a.Id)
	c.Assert(stored.RequireFIDO2 || stored.APIKeysDisabled, check.Equals, false)

	// Deleting a user removes their keys and sessions.
	c.Assert(PostWebAuthnCredential(&WebAuthnCredential{UserId: u.Id, CredentialID: "gone", PublicKey: []byte{1}}), check.IsNil)
	token, _, _ := CreateSession(u.Id)
	c.Assert(DeleteUser(u.Id), check.IsNil)
	n, _ := CountWebAuthnCredentials(u.Id)
	c.Assert(n, check.Equals, 0)
	_, err = GetUserBySessionToken(token)
	c.Assert(err, check.Equals, ErrSessionNotFound)
}
