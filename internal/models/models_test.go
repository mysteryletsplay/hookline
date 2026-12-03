package models

import (
	"fmt"
	"gorm.io/gorm"
	"testing"

	"github.com/hookline/hookline/internal/config"
	"gopkg.in/check.v1"
)

// Hook up gocheck into the "go test" runner.
func Test(t *testing.T) { check.TestingT(t) }

type ModelsSuite struct {
	config *config.Config
}

var _ = check.Suite(&ModelsSuite{})

func (s *ModelsSuite) SetUpSuite(c *check.C) {
	conf := &config.Config{
		DBName:         "sqlite3",
		DBPath:         ":memory:",
		MigrationsPath: "../../db/db_sqlite3/migrations/",
	}
	s.config = conf
	err := Setup(conf)
	if err != nil {
		c.Fatalf("Failed creating database: %v", err)
	}
}

func (s *ModelsSuite) TearDownTest(c *check.C) {
	// Clear database tables between each test. If new tables are
	// used in this test suite they will need to be cleaned up here.
	allRows().Delete(&Group{})
	allRows().Delete(&Target{})
	allRows().Delete(&GroupTarget{})
	allRows().Delete(&SMTP{})
	allRows().Delete(&Page{})
	allRows().Delete(&Result{})
	allRows().Delete(&MailLog{})
	allRows().Delete(&Event{})
	allRows().Delete(&IMAP{})
	allRows().Delete(&Campaign{})
	allRows().Delete(&Template{})
	allRows().Delete(&Attachment{})
	allRows().Delete(&Header{})
	allRows().Delete(&Tag{})
	allRows().Delete(&taggable{})
	allRows().Delete(&PhishScale{})
	allRows().Delete(&PhishScaleCue{})
	allRows().Delete(&WebAuthnCredential{})
	allRows().Delete(&AuthSession{})

	// Reset users table to default state.
	db.Not("id", 1).Delete(&User{})
	allRows().Model(&User{}).Update("username", "admin")

	// Reset organizations table to default state, preserving the default
	// organization that the multi-tenant migration creates.
	db.Not("slug", DefaultOrganizationSlug).Delete(&Organization{})
}

// dependencySets numbers the names createCampaignDependencies hands out.
var dependencySets int

func (s *ModelsSuite) createCampaignDependencies(ch *check.C, optional ...string) Campaign {
	// we use the optional parameter to pass an alternative subject
	//
	// Names are unique within an organization, so a test that asks for a
	// second set of dependencies gets numbered ones.
	suffix := ""
	if _, err := GetGroupByName("Test Group", 1); err == nil {
		dependencySets++
		suffix = fmt.Sprintf(" %d", dependencySets)
	}
	group := Group{Name: "Test Group" + suffix}
	group.Targets = []Target{
		Target{BaseRecipient: BaseRecipient{Email: "test1@example.com", FirstName: "First", LastName: "Example"}},
		Target{BaseRecipient: BaseRecipient{Email: "test2@example.com", FirstName: "Second", LastName: "Example"}},
		Target{BaseRecipient: BaseRecipient{Email: "test3@example.com", FirstName: "Second", LastName: "Example"}},
		Target{BaseRecipient: BaseRecipient{Email: "test4@example.com", FirstName: "Second", LastName: "Example"}},
	}
	group.UserId = 1
	ch.Assert(PostGroup(&group), check.Equals, nil)

	// Add a template
	t := Template{Name: "Test Template" + suffix}
	if len(optional) > 0 {
		t.Subject = optional[0]
	} else {
		t.Subject = "{{.RId}} - Subject"
	}
	t.Text = "{{.RId}} - Text"
	t.HTML = "{{.RId}} - HTML"
	t.UserId = 1
	ch.Assert(PostTemplate(&t), check.Equals, nil)

	// Add a landing page
	p := Page{Name: "Test Page" + suffix}
	p.HTML = "<html>Test</html>"
	p.UserId = 1
	ch.Assert(PostPage(&p), check.Equals, nil)

	// Add a sending profile
	smtp := SMTP{Name: "Test Page" + suffix}
	smtp.UserId = 1
	smtp.Host = "example.com"
	smtp.FromAddress = "test@test.com"
	ch.Assert(PostSMTP(&smtp), check.Equals, nil)

	c := Campaign{Name: "Test campaign"}
	c.UserId = 1
	c.Template = t
	c.Page = p
	c.SMTP = smtp
	c.Groups = []Group{group}
	return c
}

func (s *ModelsSuite) createCampaign(ch *check.C) Campaign {
	c := s.createCampaignDependencies(ch)
	// Setup and "launch" our campaign
	ch.Assert(PostCampaign(&c, c.UserId), check.Equals, nil)

	// For comparing the dates, we need to fetch the campaign again. This is
	// to solve an issue where the campaign object right now has time down to
	// the microsecond, while in MySQL it's rounded down to the second.
	c, _ = GetCampaign(c.Id, c.UserId)
	return c
}

func setupBenchmark(b *testing.B) {
	conf := &config.Config{
		DBName:         "sqlite3",
		DBPath:         ":memory:",
		MigrationsPath: "../../db/db_sqlite3/migrations/",
	}
	err := Setup(conf)
	if err != nil {
		b.Fatalf("Failed creating database: %v", err)
	}
}

func tearDownBenchmark(b *testing.B) {
	sqlDB, err := db.DB()
	if err != nil {
		b.Fatalf("error closing database: %v", err)
	}
	if err = sqlDB.Close(); err != nil {
		b.Fatalf("error closing database: %v", err)
	}
}

func resetBenchmark(b *testing.B) {
	allRows().Delete(&Group{})
	allRows().Delete(&Target{})
	allRows().Delete(&GroupTarget{})
	allRows().Delete(&SMTP{})
	allRows().Delete(&Page{})
	allRows().Delete(&Result{})
	allRows().Delete(&MailLog{})
	allRows().Delete(&Event{})
	allRows().Delete(&IMAP{})
	allRows().Delete(&Campaign{})
	allRows().Delete(&Template{})
	allRows().Delete(&Attachment{})
	allRows().Delete(&Header{})
	allRows().Delete(&Tag{})
	allRows().Delete(&taggable{})
	allRows().Delete(&PhishScale{})
	allRows().Delete(&PhishScaleCue{})
	allRows().Delete(&WebAuthnCredential{})
	allRows().Delete(&AuthSession{})

	// Reset users table to default state.
	db.Not("id", 1).Delete(&User{})
	allRows().Model(&User{}).Update("username", "admin")
}

// allRows returns a session that may update or delete a whole table, which
// gorm otherwise refuses without a WHERE clause.
func allRows() *gorm.DB {
	return db.Session(&gorm.Session{AllowGlobalUpdate: true})
}
