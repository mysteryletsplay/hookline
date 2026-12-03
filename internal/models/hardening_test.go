package models

import (
	"strings"

	"github.com/hookline/hookline/internal/crypto"
	"github.com/jinzhu/gorm"

	check "gopkg.in/check.v1"
)

// rawSMTPCredentials reads the stored columns directly, bypassing the
// decrypting AfterFind hook.
func rawSMTPCredentials(ch *check.C, id int64) (string, string) {
	var username, password string
	row := db.Table("smtp").Where("id = ?", id).Select("username, password").Row()
	ch.Assert(row.Scan(&username, &password), check.Equals, nil)
	return username, password
}

// Creating a campaign used to write the decrypted sending profile back to
// the database, silently undoing encryption at rest.
func (s *ModelsSuite) TestCampaignKeepsSMTPCredentialsEncrypted(ch *check.C) {
	key, err := crypto.GenerateKey()
	ch.Assert(err, check.Equals, nil)
	defer crypto.SetKeyForTesting(key)()

	c := s.createCampaignDependencies(ch)
	profile, err := GetSMTPByName(c.SMTP.Name, 1)
	ch.Assert(err, check.Equals, nil)
	profile.Username = "smtp-user"
	profile.Password = "smtp-secret"
	ch.Assert(PutSMTP(&profile), check.Equals, nil)

	username, password := rawSMTPCredentials(ch, profile.Id)
	ch.Assert(strings.HasPrefix(username, crypto.Prefix), check.Equals, true)
	ch.Assert(strings.HasPrefix(password, crypto.Prefix), check.Equals, true)

	ch.Assert(PostCampaign(&c, 1), check.Equals, nil)
	ch.Assert(CompleteCampaign(c.Id, 1), check.Equals, nil)

	username, password = rawSMTPCredentials(ch, profile.Id)
	ch.Assert(strings.HasPrefix(username, crypto.Prefix), check.Equals, true)
	ch.Assert(strings.HasPrefix(password, crypto.Prefix), check.Equals, true)

	// The caller's struct and every loader still see plaintext, including
	// the lightweight context the mail worker builds its SMTP dialer from.
	ch.Assert(c.SMTP.Password, check.Equals, "smtp-secret")
	mailCtx, err := GetCampaignMailContext(c.Id)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(mailCtx.SMTP.Username, check.Equals, "smtp-user")
	ch.Assert(mailCtx.SMTP.Password, check.Equals, "smtp-secret")
	full, err := GetCampaign(c.Id, 1)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(full.SMTP.Password, check.Equals, "smtp-secret")
	listed, err := GetCampaigns(1)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(len(listed), check.Equals, 1)
	ch.Assert(listed[0].SMTP.Password, check.Equals, "smtp-secret")
}

// An event keeps its plaintext details in memory after it was saved.
func (s *ModelsSuite) TestEventDetailsStayPlaintextInMemory(ch *check.C) {
	key, err := crypto.GenerateKey()
	ch.Assert(err, check.Equals, nil)
	defer crypto.SetKeyForTesting(key)()

	campaign := s.createCampaign(ch)
	e := &Event{Email: "test1@example.com", Message: EventDataSubmit, Details: `{"payload":{"password":["hunter2"]}}`}
	ch.Assert(AddEvent(e, campaign.Id), check.Equals, nil)
	ch.Assert(e.Details, check.Equals, `{"payload":{"password":["hunter2"]}}`)

	var raw string
	row := db.Table("events").Where("id = ?", e.Id).Select("details").Row()
	ch.Assert(row.Scan(&raw), check.Equals, nil)
	ch.Assert(strings.HasPrefix(raw, crypto.Prefix), check.Equals, true)
	db.Where("campaign_id=?", campaign.Id).Delete(&Event{})
}

// Startup must fail loudly when the key cannot read the database.
func (s *ModelsSuite) TestEncryptionConfigCheck(ch *check.C) {
	ch.Assert(checkEncryptionConfig(), check.Equals, nil)

	key, err := crypto.GenerateKey()
	ch.Assert(err, check.Equals, nil)
	restore := crypto.SetKeyForTesting(key)
	smtp := SMTP{Name: "Encrypted", Host: "1.1.1.1:25", FromAddress: "foo@example.com", UserId: 1, Password: "secret"}
	ch.Assert(PostSMTP(&smtp), check.Equals, nil)
	ch.Assert(checkEncryptionConfig(), check.Equals, nil)
	restore()

	// Encrypted rows, but no key.
	err = checkEncryptionConfig()
	ch.Assert(err, check.NotNil)
	ch.Assert(strings.Contains(err.Error(), "is not set"), check.Equals, true)

	// Encrypted rows, but a different key.
	other, err := crypto.GenerateKey()
	ch.Assert(err, check.Equals, nil)
	restore = crypto.SetKeyForTesting(other)
	err = checkEncryptionConfig()
	ch.Assert(err, check.NotNil)
	ch.Assert(strings.Contains(err.Error(), "does not match"), check.Equals, true)
	restore()

	// A malformed key.
	restore = crypto.SetKeyForTesting("not-a-valid-key")
	ch.Assert(checkEncryptionConfig(), check.Equals, crypto.ErrInvalidKey)
	restore()
}

// A database upgraded from GoPhish has admins but no Super Admin.
func (s *ModelsSuite) TestEnsureSuperAdminPromotesOldestAdmin(ch *check.C) {
	superAdminRole, err := GetRoleBySlug(RoleSuperAdmin)
	ch.Assert(err, check.Equals, nil)
	adminRole, err := GetRoleBySlug(RoleAdmin)
	ch.Assert(err, check.Equals, nil)
	second := User{Username: "second-admin", Hash: "x", ApiKey: "second-admin-key", Role: adminRole, RoleID: adminRole.ID, OrganizationId: 1}
	ch.Assert(PutUser(&second), check.Equals, nil)
	defer db.Model(&User{}).Where("id=?", 1).UpdateColumn("role_id", superAdminRole.ID)

	// Nothing changes while a Super Admin exists.
	ch.Assert(ensureSuperAdmin(superAdminRole), check.Equals, nil)
	u, err := GetUser(second.Id)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(u.Role.Slug, check.Equals, RoleAdmin)

	// Simulate the upgraded database: everybody is a plain admin.
	err = db.Model(&User{}).Where("id=?", 1).UpdateColumn("role_id", adminRole.ID).Error
	ch.Assert(err, check.Equals, nil)
	ch.Assert(ensureSuperAdmin(superAdminRole), check.Equals, nil)
	first, err := GetUser(1)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(first.Role.Slug, check.Equals, RoleSuperAdmin)
	u, err = GetUser(second.Id)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(u.Role.Slug, check.Equals, RoleAdmin)
}

// The default organization is looked up by slug at startup.
func (s *ModelsSuite) TestDefaultOrganizationSlugIsFixed(ch *check.C) {
	org, err := GetDefaultOrganization()
	ch.Assert(err, check.Equals, nil)
	originalName := org.Name

	org.Slug = "renamed"
	ch.Assert(PutOrganization(&org), check.Equals, ErrDefaultOrganizationSlug)
	_, err = GetDefaultOrganization()
	ch.Assert(err, check.Equals, nil)

	// Renaming it is fine.
	org.Slug = DefaultOrganizationSlug
	org.Name = "Head Office"
	ch.Assert(PutOrganization(&org), check.Equals, nil)
	org.Name = originalName
	ch.Assert(PutOrganization(&org), check.Equals, nil)
}

// A caller-supplied id must not turn a create into an overwrite.
func (s *ModelsSuite) TestPostOrganizationIgnoresID(ch *check.C) {
	def, err := GetDefaultOrganization()
	ch.Assert(err, check.Equals, nil)

	o := Organization{Id: def.Id, Name: "Intruder"}
	ch.Assert(PostOrganization(&o), check.Equals, nil)
	ch.Assert(o.Id, check.Not(check.Equals), def.Id)

	still, err := GetDefaultOrganization()
	ch.Assert(err, check.Equals, nil)
	ch.Assert(still.Id, check.Equals, def.Id)
	ch.Assert(still.Name, check.Equals, def.Name)
}

func (s *ModelsSuite) TestGetCampaignByID(ch *check.C) {
	campaign := s.createCampaign(ch)
	got, err := GetCampaignByID(campaign.Id)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(got.OrganizationId, check.Equals, campaign.OrganizationId)
	_, err = GetCampaignByID(campaign.Id + 1000)
	ch.Assert(err, check.Equals, gorm.ErrRecordNotFound)
}
