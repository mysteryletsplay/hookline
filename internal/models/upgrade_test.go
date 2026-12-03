package models

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/hookline/hookline/internal/config"
	"github.com/hookline/hookline/internal/crypto"
	goose "github.com/pressly/goose/v3"
	"gorm.io/gorm"
)

// upgradeFixtureKey is the encryption key the hookline-0.2.0 fixture was
// written with. It protects nothing but that fixture.
const upgradeFixtureKey = "nybDQkjzYhguOlYsf2vHoQytMVfpl/IKd7BhYmSbpSw="

// The fixtures in testdata/upgrade are dumps of databases written by the
// releases before the move to gorm v2 and goose v3 (jinzhu/gorm and
// liamstask/goose), including their goose_db_version table:
//
//   - gophish-0.12.1.sql: the schema of upstream GoPhish 0.12.1, so every
//     HookLine migration is still pending.
//   - hookline-0.2.0.sql: HookLine 0.2.0 with two organizations and
//     encrypted credentials and event details.
//
// An existing installation must come up from either without any manual step.
func openUpgradeFixture(t *testing.T, name, key string) {
	t.Helper()
	dump, err := os.ReadFile(filepath.Join("testdata", "upgrade", name))
	if err != nil {
		t.Fatalf("error reading fixture: %v", err)
	}
	path := filepath.Join(t.TempDir(), "upgrade.db")
	raw, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatalf("error creating database: %v", err)
	}
	if _, err = raw.Exec(string(dump)); err != nil {
		t.Fatalf("error loading fixture: %v", err)
	}
	if err = raw.Close(); err != nil {
		t.Fatalf("error closing database: %v", err)
	}

	prevDB, prevConf := db, conf
	restoreKey := crypto.SetKeyForTesting(key)
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
		db, conf = prevDB, prevConf
		restoreKey()
	})
	err = Setup(&config.Config{
		DBName:         "sqlite3",
		DBPath:         path,
		MigrationsPath: "../../db/db_sqlite3/migrations/",
	})
	if err != nil {
		t.Fatalf("an existing database did not come up: %v", err)
	}
}

// latestMigration returns the version of the newest migration file.
func latestMigration(t *testing.T) int64 {
	t.Helper()
	files, err := filepath.Glob("../../db/db_sqlite3/migrations/*.sql")
	if err != nil || len(files) == 0 {
		t.Fatalf("no migrations found: %v", err)
	}
	sort.Strings(files)
	version, err := strconv.ParseInt(strings.SplitN(filepath.Base(files[len(files)-1]), "_", 2)[0], 10, 64)
	if err != nil {
		t.Fatalf("unexpected migration file name: %v", err)
	}
	return version
}

func assertMigrated(t *testing.T) {
	t.Helper()
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	got, err := goose.GetDBVersion(sqlDB)
	if err != nil {
		t.Fatalf("error reading the schema version: %v", err)
	}
	if want := latestMigration(t); got != want {
		t.Fatalf("schema version is %d, expected %d", got, want)
	}
}

func TestUpgradeFromGophish(t *testing.T) {
	openUpgradeFixture(t, "gophish-0.12.1.sql", "")
	assertMigrated(t)

	org, err := GetDefaultOrganization()
	if err != nil {
		t.Fatalf("no default organization: %v", err)
	}
	// The only administrator becomes the Super Admin; everybody lands in
	// the default organization.
	admin, err := GetUserByUsername("admin")
	if err != nil {
		t.Fatalf("error getting admin: %v", err)
	}
	if admin.Role.Slug != RoleSuperAdmin || admin.OrganizationId != org.Id {
		t.Fatalf("unexpected admin after upgrade: role %q, organization %d", admin.Role.Slug, admin.OrganizationId)
	}
	if admin.ApiKey != "gophishapikey00000000000000000000000000000000000000000000000000001" {
		t.Fatalf("the API key changed: %q", admin.ApiKey)
	}
	operator, err := GetUserByUsername("operator")
	if err != nil || operator.Role.Slug != RoleUser || operator.OrganizationId != org.Id {
		t.Fatalf("unexpected operator after upgrade: %+v (%v)", operator, err)
	}

	// Everything that existed belongs to the default organization now.
	templates, err := GetTemplates(org.Id)
	if err != nil || len(templates) != 2 {
		t.Fatalf("expected 2 templates, got %d (%v)", len(templates), err)
	}
	tmpl, err := GetTemplateByName("Old Template", org.Id)
	if err != nil || len(tmpl.Attachments) != 1 || tmpl.Attachments[0].Name != "a.txt" {
		t.Fatalf("unexpected template: %+v (%v)", tmpl, err)
	}
	// Gophish allowed two templates of the same name. Names are unique
	// within an organization now, so the newer one was renamed.
	renamed, err := GetTemplateByName("Old Template (2)", org.Id)
	if err != nil || renamed.Id != 2 {
		t.Fatalf("expected the duplicate template to be renamed: %+v (%v)", renamed, err)
	}
	smtp, err := GetSMTPByName("Old Relay", org.Id)
	if err != nil {
		t.Fatalf("error getting sending profile: %v", err)
	}
	if smtp.Username != "legacy-user" || smtp.Password != "legacy-secret" || len(smtp.Headers) != 1 {
		t.Fatalf("unexpected sending profile: %+v", smtp)
	}
	group, err := GetGroupByName("Old Group", org.Id)
	if err != nil || len(group.Targets) != 2 {
		t.Fatalf("unexpected group: %+v (%v)", group, err)
	}
	campaign, err := GetCampaign(1, org.Id)
	if err != nil {
		t.Fatalf("error getting campaign: %v", err)
	}
	if campaign.Status != CampaignComplete || len(campaign.Results) != 2 || len(campaign.Events) != 2 ||
		campaign.Template.Name != "Old Template" || campaign.Page.Name != "Old Page" || campaign.SMTP.Name != "Old Relay" {
		t.Fatalf("unexpected campaign: %+v", campaign)
	}
	if !strings.Contains(campaign.Events[1].Details, "abc1234") {
		t.Fatalf("event details were not kept: %q", campaign.Events[1].Details)
	}
	imap, err := GetIMAP(admin.Id)
	if err != nil || len(imap) != 1 || imap[0].Password != "legacy-imap-secret" {
		t.Fatalf("unexpected IMAP settings: %+v (%v)", imap, err)
	}
	hooks, err := GetWebhooks()
	if err != nil || len(hooks) != 1 {
		t.Fatalf("expected 1 webhook, got %d (%v)", len(hooks), err)
	}

	// The upgraded database takes new work.
	stats, err := GetCampaignSummary(1, org.Id)
	if err != nil || stats.Stats.Total != 2 || stats.Stats.ClickedLink != 1 || stats.Stats.EmailReported != 1 {
		t.Fatalf("unexpected campaign stats: %+v (%v)", stats.Stats, err)
	}
	next := Campaign{
		Name:     "After the upgrade",
		Template: Template{Name: "Old Template"},
		Page:     Page{Name: "Old Page"},
		SMTP:     SMTP{Name: "Old Relay"},
		Groups:   []Group{{Name: "Old Group"}},
		URL:      "http://phish.example.com",
	}
	next.OrganizationId = org.Id
	if err = PostCampaign(&next, admin.Id); err != nil {
		t.Fatalf("error launching a campaign on the upgraded database: %v", err)
	}
	if len(next.Results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(next.Results))
	}
}

func TestUpgradeFromHookLine020(t *testing.T) {
	openUpgradeFixture(t, "hookline-0.2.0.sql", upgradeFixtureKey)
	assertMigrated(t)

	admin, err := GetUserByUsername("admin")
	if err != nil || admin.Role.Slug != RoleSuperAdmin || admin.OrganizationId != 1 {
		t.Fatalf("unexpected admin: %+v (%v)", admin, err)
	}
	acmeAdmin, err := GetUserByUsername("acme-admin")
	if err != nil || acmeAdmin.Role.Slug != RoleAdmin || acmeAdmin.OrganizationId != 2 || acmeAdmin.Organization.Name != "Acme GmbH" {
		t.Fatalf("unexpected organization admin: %+v (%v)", acmeAdmin, err)
	}

	// Each organization still sees its own objects only, and credentials
	// written by the previous release still decrypt.
	for oid := int64(1); oid <= 2; oid++ {
		n := strconv.FormatInt(oid, 10)
		smtps, err := GetSMTPs(oid)
		if err != nil || len(smtps) != 1 {
			t.Fatalf("organization %d: expected 1 sending profile, got %d (%v)", oid, len(smtps), err)
		}
		if smtps[0].Name != "Relay "+n || smtps[0].Username != "smtp-user-"+n || smtps[0].Password != "smtp-secret-"+n || len(smtps[0].Headers) != 1 {
			t.Fatalf("organization %d: unexpected sending profile %+v", oid, smtps[0])
		}
		templates, err := GetTemplates(oid)
		if err != nil || len(templates) != 1 || templates[0].Name != "Payroll "+n || len(templates[0].Attachments) != 1 {
			t.Fatalf("organization %d: unexpected templates %+v (%v)", oid, templates, err)
		}
		pages, err := GetPages(oid)
		if err != nil || len(pages) != 1 || pages[0].Name != "Login "+n {
			t.Fatalf("organization %d: unexpected pages %+v (%v)", oid, pages, err)
		}
		groups, err := GetGroups(oid)
		if err != nil || len(groups) != 1 || len(groups[0].Targets) != 2 {
			t.Fatalf("organization %d: unexpected groups %+v (%v)", oid, groups, err)
		}
		campaigns, err := GetCampaigns(oid)
		if err != nil || len(campaigns) != 1 || campaigns[0].Name != "Q4 "+n || len(campaigns[0].Results) != 2 {
			t.Fatalf("organization %d: unexpected campaigns %+v (%v)", oid, campaigns, err)
		}
	}
	for _, check := range []struct {
		name string
		err  error
	}{
		{"campaign", second(GetCampaign(2, 1))},
		{"campaign results", second(GetCampaignResults(2, 1))},
		{"campaign summary", second(GetCampaignSummary(2, 1))},
		{"template", second(GetTemplate(2, 1))},
		{"page", second(GetPage(2, 1))},
		{"sending profile", second(GetSMTP(2, 1))},
		{"group", second(GetGroup(2, 1))},
		{"group summary", second(GetGroupSummary(2, 1))},
	} {
		if !errors.Is(check.err, gorm.ErrRecordNotFound) {
			t.Errorf("organization 1 can read the %s of organization 2: %v", check.name, check.err)
		}
	}

	campaign, err := GetCampaign(2, 2)
	if err != nil {
		t.Fatalf("error getting campaign: %v", err)
	}
	var submitted string
	for _, e := range campaign.Events {
		if e.Message == EventDataSubmit {
			submitted = e.Details
		}
	}
	if !strings.Contains(submitted, "anna") {
		t.Fatalf("the submitted data did not decrypt: %q", submitted)
	}
	imap, err := GetIMAP(admin.Id)
	if err != nil || len(imap) != 1 || imap[0].Username != "reports@example.com" || imap[0].Password != "imap-secret" {
		t.Fatalf("unexpected IMAP settings: %+v (%v)", imap, err)
	}

	// Writing through the new stack keeps the credentials encrypted and
	// leaves the other organization alone.
	profile, err := GetSMTP(2, 2)
	if err != nil {
		t.Fatalf("error getting sending profile: %v", err)
	}
	profile.Password = "rotated-secret"
	if err = PutSMTP(&profile); err != nil {
		t.Fatalf("error updating sending profile: %v", err)
	}
	var stored string
	if err = db.Table("smtp").Where("id = ?", 2).Select("password").Row().Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(stored, crypto.Prefix) {
		t.Fatalf("the password was stored unencrypted: %q", stored)
	}
	if other, err := GetSMTP(1, 1); err != nil || other.Password != "smtp-secret-1" {
		t.Fatalf("the other organization's profile changed: %+v (%v)", other, err)
	}
	analytics, err := GetOrganizationAnalytics(2)
	// One of the two mails could not be delivered, so one person counts.
	if err != nil || analytics.Campaigns != 1 || analytics.People != 1 || analytics.Risk.High != 1 {
		t.Fatalf("unexpected analytics: %+v (%v)", analytics, err)
	}
}

// A database whose schema is already current must start without running
// anything, any number of times.
func TestSetupIsRepeatable(t *testing.T) {
	openUpgradeFixture(t, "hookline-0.2.0.sql", upgradeFixtureKey)
	before := conf
	if sqlDB, err := db.DB(); err == nil {
		_ = sqlDB.Close()
	}
	if err := Setup(before); err != nil {
		t.Fatalf("second start failed: %v", err)
	}
	assertMigrated(t)
	var versions int64
	if err := db.Table("goose_db_version").Count(&versions).Error; err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(before.MigrationsPath, "*.sql"))
	if err != nil {
		t.Fatal(err)
	}
	// goose keeps one extra row for the initial version 0.
	if expected := int64(len(files) + 1); versions != expected {
		t.Fatalf("expected the %d recorded migrations to stay as they are, got %d", expected, versions)
	}
}

func second[T any](_ T, err error) error { return err }
