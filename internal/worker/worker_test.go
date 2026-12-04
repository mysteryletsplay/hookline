package worker

import (
	"bytes"
	"context"
	"strings"

	"fmt"
	"github.com/hookline/hookline/internal/audit"
	"testing"
	"time"

	"github.com/hookline/hookline/internal/config"
	"github.com/hookline/hookline/internal/mailer"
	"github.com/hookline/hookline/internal/models"
)

type logMailer struct {
	queue chan []mailer.Mail
}

func (m *logMailer) Start(ctx context.Context) {}

func (m *logMailer) Queue(ms []mailer.Mail) {
	m.queue <- ms
}

// testContext is context to cover API related functions
type testContext struct {
	config *config.Config
}

func setupTest(t *testing.T) *testContext {
	conf := &config.Config{
		DBName:         "sqlite3",
		DBPath:         ":memory:",
		MigrationsPath: "../../db/db_sqlite3/migrations/",
	}
	err := models.Setup(conf)
	if err != nil {
		t.Fatalf("Failed creating database: %v", err)
	}
	ctx := &testContext{}
	ctx.config = conf
	createTestData(t, ctx)
	return ctx
}

func createTestData(t *testing.T, ctx *testContext) {
	ctx.config.TestFlag = true
	// Add a group
	group := models.Group{Name: "Test Group"}
	for i := 0; i < 10; i++ {
		group.Targets = append(group.Targets, models.Target{
			BaseRecipient: models.BaseRecipient{
				Email:     fmt.Sprintf("test%d@example.com", i),
				FirstName: "First",
				LastName:  "Example"}})
	}
	group.UserId = 1
	models.PostGroup(&group)

	// Add a template
	template := models.Template{Name: "Test Template"}
	template.Subject = "Test subject"
	template.Text = "Text text"
	template.HTML = "<html>Test</html>"
	template.UserId = 1
	models.PostTemplate(&template)

	// Add a landing page
	p := models.Page{Name: "Test Page"}
	p.HTML = "<html>Test</html>"
	p.UserId = 1
	models.PostPage(&p)

	// Add a sending profile
	smtp := models.SMTP{Name: "Test Page"}
	smtp.UserId = 1
	smtp.Host = "example.com"
	smtp.FromAddress = "test@test.com"
	models.PostSMTP(&smtp)
}

func setupCampaign(id int) (*models.Campaign, error) {
	// Setup and "launch" our campaign
	// Set the status such that no emails are attempted
	c := models.Campaign{Name: fmt.Sprintf("Test campaign - %d", id)}
	c.UserId = 1
	template, err := models.GetTemplate(1, 1)
	if err != nil {
		return nil, err
	}
	c.Template = template

	page, err := models.GetPage(1, 1)
	if err != nil {
		return nil, err
	}
	c.Page = page

	smtp, err := models.GetSMTP(1, 1)
	if err != nil {
		return nil, err
	}
	c.SMTP = smtp

	group, err := models.GetGroup(1, 1)
	if err != nil {
		return nil, err
	}
	c.Groups = []models.Group{group}
	err = models.PostCampaign(&c, c.UserId)
	if err != nil {
		return nil, err
	}
	err = c.UpdateStatus(models.CampaignEmailsSent)
	return &c, err
}

func TestMailLogGrouping(t *testing.T) {
	setupTest(t)

	// Create the campaigns and unlock the maillogs so that they're picked up
	// by the worker
	for i := 0; i < 10; i++ {
		campaign, err := setupCampaign(i)
		if err != nil {
			t.Fatalf("error creating campaign: %v", err)
		}
		ms, err := models.GetMailLogsByCampaign(campaign.Id)
		if err != nil {
			t.Fatalf("error getting maillogs for campaign: %v", err)
		}
		for _, m := range ms {
			m.Unlock()
		}
	}

	lm := &logMailer{queue: make(chan []mailer.Mail)}
	worker := &DefaultWorker{}
	worker.mailer = lm

	// Trigger the worker, generating the maillogs and sending them to the
	// mailer
	worker.processCampaigns(time.Now())

	// Verify that each slice of maillogs received belong to the same campaign
	for i := 0; i < 10; i++ {
		ms := <-lm.queue
		maillog, ok := ms[0].(*models.MailLog)
		if !ok {
			t.Fatalf("unable to cast mail to models.MailLog")
		}
		expected := maillog.CampaignId
		for _, m := range ms {
			maillog, ok = m.(*models.MailLog)
			if !ok {
				t.Fatalf("unable to cast mail to models.MailLog")
			}
			got := maillog.CampaignId
			if got != expected {
				t.Fatalf("unexpected campaign ID received for maillog: got %d expected %d", got, expected)
			}
		}
	}
}

// The worker completes a campaign whose waiting period has passed, inside
// the campaign's own organization, and anonymizes it when it was set up as
// an anonymous campaign. Others are left alone.
func TestAutoCompleteCampaigns(t *testing.T) {
	ctx := setupTest(t)
	createTestData(t, ctx)
	var buf bytes.Buffer
	t.Cleanup(audit.SetWriter(&buf))

	due, err := setupCampaign(100)
	if err != nil {
		t.Fatal(err)
	}
	notYet, err := setupCampaign(101)
	if err != nil {
		t.Fatal(err)
	}
	manual, err := setupCampaign(102)
	if err != nil {
		t.Fatal(err)
	}
	set := func(id int64, values map[string]interface{}) {
		t.Helper()
		if err := models.UpdateCampaignForTesting(id, values); err != nil {
			t.Fatal(err)
		}
	}
	old := time.Now().UTC().AddDate(0, 0, -10)
	set(due.Id, map[string]interface{}{"auto_complete_after_days": 7, "launch_date": old, "scrub_on_complete": true})
	set(notYet.Id, map[string]interface{}{"auto_complete_after_days": 30, "launch_date": old})
	set(manual.Id, map[string]interface{}{"auto_complete_after_days": 0, "launch_date": old})

	w := &DefaultWorker{}
	w.autoCompleteCampaigns(time.Now())

	status := func(id int64) models.Campaign {
		t.Helper()
		c, err := models.GetCampaign(id, 1)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	if c := status(due.Id); c.Status != models.CampaignComplete || !c.Anonymized() {
		t.Fatalf("expected the due campaign to be completed and anonymized: %q %v", c.Status, c.ScrubbedDate)
	}
	for _, id := range []int64{notYet.Id, manual.Id} {
		if c := status(id); c.Status == models.CampaignComplete || c.Anonymized() {
			t.Fatalf("campaign %d was completed although it was not due", id)
		}
	}
	log := buf.String()
	for _, want := range []string{`"event":"campaign_completed"`, `"event":"campaign_scrubbed"`, `"organization_id":1`, `"automatic":true`} {
		if !strings.Contains(log, want) {
			t.Fatalf("audit log lacks %s: %s", want, log)
		}
	}
	if strings.Count(log, "\n") != 2 {
		t.Fatalf("expected two audit entries, got: %s", log)
	}
}
