package models

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	mysqldriver "github.com/go-sql-driver/mysql"
	"github.com/hookline/hookline/internal/config"
	"github.com/hookline/hookline/internal/crypto"
	"gorm.io/gorm"
)

// MySQLTestDSN names the environment variable with the DSN of a MySQL
// database that exists only for tests, for example
//
//	HOOKLINE_TEST_MYSQL_DSN='hookline:hookline@tcp(127.0.0.1:3306)/hookline_test?charset=utf8mb4&parseTime=True&loc=UTC'
//
// Without it the MySQL test is skipped, so `go test ./...` never needs a
// database server. CI runs it twice (see .github/workflows/ci.yml): once on
// a database the previous release created, to prove the upgrade, and once
// with HOOKLINE_TEST_MYSQL_RESET=1 on an empty one, to run the whole
// migration chain.
const (
	MySQLTestDSN   = "HOOKLINE_TEST_MYSQL_DSN"
	MySQLTestReset = "HOOKLINE_TEST_MYSQL_RESET"
)

var testDatabaseName = regexp.MustCompile(`(^|[_-])test([_-]|$)`)

// dropMySQLTables empties the test database. It refuses any database whose
// name does not say that it is one.
func dropMySQLTables(t *testing.T, dsn string) {
	t.Helper()
	parsed, err := mysqldriver.ParseDSN(dsn)
	if err != nil {
		t.Fatalf("invalid DSN: %v", err)
	}
	if !testDatabaseName.MatchString(parsed.DBName) {
		t.Fatalf("refusing to drop the tables of %q: the database name must contain \"test\"", parsed.DBName)
	}
	raw, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	rows, err := raw.Query("SELECT table_name FROM information_schema.tables WHERE table_schema = ?", parsed.DBName)
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var name string
		if err = rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		tables = append(tables, name)
	}
	_ = rows.Close()
	for _, name := range tables {
		if _, err = raw.Exec("DROP TABLE `" + name + "`"); err != nil {
			t.Fatalf("error dropping %s: %v", name, err)
		}
	}
}

func TestMySQL(t *testing.T) {
	dsn := os.Getenv(MySQLTestDSN)
	if dsn == "" {
		t.Skipf("%s is not set", MySQLTestDSN)
	}
	if os.Getenv(MySQLTestReset) == "1" {
		dropMySQLTables(t, dsn)
	}
	prevDB, prevConf := db, conf
	restoreKey := crypto.SetKeyForTesting("")
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
		db, conf = prevDB, prevConf
		restoreKey()
	})
	err := Setup(&config.Config{
		DBName:         "mysql",
		DBPath:         dsn,
		MigrationsPath: "../../db/db_mysql/migrations/",
	})
	if err != nil {
		t.Fatalf("Setup on MySQL: %v", err)
	}

	var version int64
	if err = db.Raw("SELECT MAX(version_id) FROM goose_db_version WHERE is_applied").Scan(&version).Error; err != nil {
		t.Fatalf("error reading the schema version: %v", err)
	}
	if want := latestMigration(t); version != want {
		t.Fatalf("schema version is %d, expected %d", version, want)
	}

	admin, err := GetUserByUsername(DefaultAdminUsername)
	if err != nil {
		t.Fatalf("no bootstrap admin: %v", err)
	}
	if admin.Role.Slug != RoleSuperAdmin || admin.OrganizationId == 0 || admin.ApiKey == "" {
		t.Fatalf("unexpected bootstrap admin: %+v", admin)
	}

	// Every model maps onto the MySQL schema.
	for _, model := range []interface{}{
		&User{}, &Organization{}, &Role{}, &Permission{}, &Campaign{}, &Event{}, &Result{}, &MailLog{},
		&Group{}, &Target{}, &GroupTarget{}, &Template{}, &Attachment{}, &Page{}, &SMTP{}, &Header{},
		&IMAP{}, &Webhook{}, &EmailRequest{},
	} {
		stmt := db.Model(model).Statement
		if err = stmt.Parse(model); err != nil {
			t.Fatalf("%T: %v", model, err)
		}
		for _, name := range stmt.Schema.DBNames {
			if !db.Migrator().HasColumn(model, name) {
				t.Errorf("%T: column %q missing in table %q", model, name, stmt.Schema.Table)
			}
		}
	}

	// From here on with encryption, as in production.
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	defer crypto.SetKeyForTesting(key)()

	// Two organizations with the same object names: neither may see the
	// other's rows.
	type tenant struct {
		org      Organization
		campaign Campaign
		smtp     SMTP
		group    Group
	}
	tenants := make([]tenant, 2)
	for i := range tenants {
		tn := &tenants[i]
		tn.org = Organization{Name: fmt.Sprintf("MySQL IT %d", i)}
		if err = PostOrganization(&tn.org); err != nil {
			t.Fatalf("PostOrganization: %v", err)
		}
		oid := tn.org.Id
		defer func() {
			if err := DeleteOrganization(oid); err != nil {
				t.Errorf("DeleteOrganization: %v", err)
			}
		}()

		tmpl := Template{Name: "Template", Subject: "Subject", HTML: "<html>{{.URL}}</html>", UserId: admin.Id, OrganizationId: oid,
			Attachments: []Attachment{{Name: "a.txt", Type: "text/plain", Content: "VGVzdA=="}}}
		if err = PostTemplate(&tmpl); err != nil {
			t.Fatalf("PostTemplate: %v", err)
		}
		page := Page{Name: "Page", HTML: "<html><body></body></html>", UserId: admin.Id, OrganizationId: oid}
		if err = PostPage(&page); err != nil {
			t.Fatalf("PostPage: %v", err)
		}
		tn.smtp = SMTP{Name: "Profile", Host: "127.0.0.1:2525", FromAddress: "it@example.com", UserId: admin.Id, OrganizationId: oid,
			Username: fmt.Sprintf("user-%d", i), Password: fmt.Sprintf("secret-%d", i), Headers: []Header{{Key: "X-Test", Value: "1"}}}
		if err = PostSMTP(&tn.smtp); err != nil {
			t.Fatalf("PostSMTP: %v", err)
		}
		tn.group = Group{Name: "Group", UserId: admin.Id, OrganizationId: oid, Targets: []Target{
			{BaseRecipient: BaseRecipient{Email: fmt.Sprintf("a%d@example.com", i), FirstName: "A", Position: "Finance"}},
			{BaseRecipient: BaseRecipient{Email: fmt.Sprintf("b%d@example.com", i), FirstName: "B", Position: "IT"}},
		}}
		if err = PostGroup(&tn.group); err != nil {
			t.Fatalf("PostGroup: %v", err)
		}
		tn.campaign = Campaign{Name: "Campaign", OrganizationId: oid, URL: "http://phish.example.com",
			Template: Template{Name: "Template"}, Page: Page{Name: "Page"}, SMTP: SMTP{Name: "Profile"}, Groups: []Group{{Name: "Group"}}}
		if err = PostCampaign(&tn.campaign, admin.Id); err != nil {
			t.Fatalf("PostCampaign: %v", err)
		}
	}

	for i, tn := range tenants {
		oid, other := tn.org.Id, tenants[1-i]
		c, err := GetCampaign(tn.campaign.Id, oid)
		if err != nil {
			t.Fatalf("GetCampaign: %v", err)
		}
		if len(c.Results) != 2 || c.Template.Name != "Template" || len(c.Template.Attachments) != 1 ||
			c.SMTP.Password != fmt.Sprintf("secret-%d", i) || len(c.SMTP.Headers) != 1 {
			t.Fatalf("unexpected campaign: %+v", c)
		}
		if err = c.Results[0].HandleClickedLink(EventDetails{Payload: map[string][]string{"rid": {c.Results[0].RId}}}); err != nil {
			t.Fatalf("HandleClickedLink: %v", err)
		}
		summary, err := GetCampaignSummary(c.Id, oid)
		if err != nil || summary.Stats.Total != 2 || summary.Stats.ClickedLink != 1 || summary.Stats.OpenedEmail != 1 {
			t.Fatalf("unexpected stats: %+v (%v)", summary.Stats, err)
		}
		byPosition, err := GetCampaignStatsByPosition(c.Id, oid)
		if err != nil || len(byPosition) != 2 {
			t.Fatalf("unexpected position stats: %+v (%v)", byPosition, err)
		}

		var storedPassword, storedDetails string
		if err = db.Table("smtp").Where("id = ?", tn.smtp.Id).Select("password").Row().Scan(&storedPassword); err != nil {
			t.Fatal(err)
		}
		if err = db.Table("events").Where("campaign_id = ? AND message = ?", c.Id, EventClicked).Select("details").Row().Scan(&storedDetails); err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(storedPassword, crypto.Prefix) || !strings.HasPrefix(storedDetails, crypto.Prefix) {
			t.Fatalf("stored unencrypted: password %q, details %q", storedPassword, storedDetails)
		}

		for name, err := range map[string]error{
			"campaign":         second(GetCampaign(other.campaign.Id, oid)),
			"campaign results": second(GetCampaignResults(other.campaign.Id, oid)),
			"campaign summary": second(GetCampaignSummary(other.campaign.Id, oid)),
			"sending profile":  second(GetSMTP(other.smtp.Id, oid)),
			"group":            second(GetGroup(other.group.Id, oid)),
			"group summary":    second(GetGroupSummary(other.group.Id, oid)),
		} {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				t.Errorf("organization %d can read the %s of another organization: %v", oid, name, err)
			}
		}
		for name, count := range map[string]int{
			"campaigns": len(first(GetCampaigns(oid))), "templates": len(first(GetTemplates(oid))),
			"pages": len(first(GetPages(oid))), "sending profiles": len(first(GetSMTPs(oid))), "groups": len(first(GetGroups(oid))),
		} {
			if count != 1 {
				t.Errorf("organization %d lists %d %s, expected 1", oid, count, name)
			}
		}
		analytics, err := GetOrganizationAnalytics(oid)
		if err != nil || analytics.Campaigns != 1 {
			t.Fatalf("unexpected analytics: %+v (%v)", analytics, err)
		}
	}
}

func first[T any](v T, _ error) T { return v }
