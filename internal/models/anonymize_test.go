package models

import (
	"net/url"
	"strings"
	"time"

	"github.com/hookline/hookline/internal/crypto"
	"gorm.io/gorm"

	check "gopkg.in/check.v1"
)

// rawDump returns everything stored for a campaign's results and events as
// one string, as it sits in the database.
func rawDump(ch *check.C, cid int64) string {
	var b strings.Builder
	for _, table := range []string{"results", "events", "mail_logs"} {
		rows := []map[string]interface{}{}
		ch.Assert(db.Table(table).Where("campaign_id = ?", cid).Find(&rows).Error, check.Equals, nil)
		for _, row := range rows {
			for _, v := range row {
				switch t := v.(type) {
				case string:
					b.WriteString(t + "\n")
				case []byte:
					b.WriteString(string(t) + "\n")
				}
			}
		}
	}
	return b.String()
}

func (s *ModelsSuite) submitData(ch *check.C, c Campaign) {
	ch.Assert(db.Table("results").Where("campaign_id = ?", c.Id).
		Updates(map[string]interface{}{"position": "Finance", "status": EventSent}).Error, check.Equals, nil)
	r := Result{}
	ch.Assert(db.Where("campaign_id = ? AND email = ?", c.Id, "test1@example.com").First(&r).Error, check.Equals, nil)
	details := EventDetails{
		Payload: url.Values{"username": {"first.example"}, "password": {"hunter2-secret"}},
		Browser: map[string]string{"address": "203.0.113.77", "user-agent": "TestBrowser/1.0"},
	}
	ch.Assert(r.HandleClickedLink(details), check.Equals, nil)
	ch.Assert(r.HandleFormSubmit(details), check.Equals, nil)
	ch.Assert(db.Table("results").Where("id = ?", r.Id).
		Updates(map[string]interface{}{"ip": "203.0.113.77", "latitude": 52.5, "longitude": 13.4}).Error, check.Equals, nil)
	// A delivery error that quotes the address.
	ch.Assert(AddEvent(&Event{Email: "test2@example.com", Message: EventSendingError,
		Details: `{"error":"550 mailbox test2@example.com unknown"}`}, c.Id), check.Equals, nil)
}

func (s *ModelsSuite) TestScrubCampaignRemovesPersonalData(ch *check.C) {
	c := s.createCampaign(ch)
	oid := c.OrganizationId
	s.submitData(ch, c)
	before, err := getCampaignStats(c.Id)
	ch.Assert(err, check.Equals, nil)
	positionsBefore, err := GetCampaignStatsByPosition(c.Id, oid)
	ch.Assert(err, check.Equals, nil)

	// A running campaign is not anonymized.
	ch.Assert(ScrubCampaign(c.Id, oid), check.Equals, ErrCampaignNotComplete)
	ch.Assert(CompleteCampaign(c.Id, oid), check.Equals, nil)
	ch.Assert(strings.Contains(rawDump(ch, c.Id), "test1@example.com"), check.Equals, true)

	ch.Assert(ScrubCampaign(c.Id, oid), check.Equals, nil)

	raw := rawDump(ch, c.Id)
	for _, secret := range []string{"test1@example.com", "test2@example.com", "First", "Example", "hunter2-secret",
		"first.example", "203.0.113.77", "TestBrowser"} {
		ch.Assert(strings.Contains(raw, secret), check.Equals, false, check.Commentf("%q is still stored", secret))
	}

	got, err := GetCampaign(c.Id, oid)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(got.Anonymized(), check.Equals, true)
	ch.Assert(len(got.Results), check.Equals, 4)
	seen := map[string]bool{}
	for _, r := range got.Results {
		ch.Assert(r.Email, check.Equals, "anonymized-"+r.RId)
		ch.Assert(seen[r.Email], check.Equals, false)
		seen[r.Email] = true
		ch.Assert(r.FirstName, check.Equals, "Anonymized")
		ch.Assert(r.LastName, check.Equals, "")
		ch.Assert(r.IP, check.Equals, "")
		ch.Assert(r.Latitude, check.Equals, float64(0))
		// The department stays for the statistics.
		ch.Assert(r.Position, check.Equals, "Finance")
	}
	// Every event still belongs to one of the pseudonyms.
	ch.Assert(len(got.Events) > 0, check.Equals, true)
	for _, e := range got.Events {
		if e.Email != "" {
			ch.Assert(seen[e.Email], check.Equals, true, check.Commentf("event of %q", e.Email))
		}
		ch.Assert(strings.Contains(e.Details, "payload"), check.Equals, false)
		ch.Assert(strings.Contains(e.Details, "browser"), check.Equals, false)
	}

	// The figures are what they were.
	after, err := getCampaignStats(c.Id)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(after, check.DeepEquals, before)
	ch.Assert(after.SubmittedData, check.Equals, int64(1))
	positionsAfter, err := GetCampaignStatsByPosition(c.Id, oid)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(positionsAfter, check.DeepEquals, positionsBefore)

	// Doing it again changes nothing.
	first := *got.ScrubbedDate
	ch.Assert(ScrubCampaign(c.Id, oid), check.Equals, nil)
	again, err := GetCampaign(c.Id, oid)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(again.ScrubbedDate.Equal(first), check.Equals, true)
}

func (s *ModelsSuite) TestScrubKeepsEventDetailsEncrypted(ch *check.C) {
	key, err := crypto.GenerateKey()
	ch.Assert(err, check.Equals, nil)
	defer crypto.SetKeyForTesting(key)()

	c := s.createCampaign(ch)
	s.submitData(ch, c)
	ch.Assert(CompleteCampaign(c.Id, c.OrganizationId), check.Equals, nil)
	ch.Assert(ScrubCampaign(c.Id, c.OrganizationId), check.Equals, nil)

	stored := []string{}
	ch.Assert(db.Table("events").Where("campaign_id = ? AND details <> ''", c.Id).Pluck("details", &stored).Error, check.Equals, nil)
	ch.Assert(len(stored) > 0, check.Equals, true)
	for _, d := range stored {
		ch.Assert(strings.HasPrefix(d, crypto.Prefix), check.Equals, true)
	}
	got, err := GetCampaign(c.Id, c.OrganizationId)
	ch.Assert(err, check.Equals, nil)
	for _, e := range got.Events {
		ch.Assert(strings.Contains(e.Details, "hunter2"), check.Equals, false)
		if e.Message == EventSendingError {
			ch.Assert(strings.Contains(e.Details, "550 mailbox anonymized-"), check.Equals, true)
		}
	}
}

func (s *ModelsSuite) TestScrubCampaignStaysInsideTheOrganization(ch *check.C) {
	c := s.createCampaign(ch)
	ch.Assert(CompleteCampaign(c.Id, c.OrganizationId), check.Equals, nil)
	other := Organization{Name: "Other Org"}
	ch.Assert(PostOrganization(&other), check.Equals, nil)

	ch.Assert(ScrubCampaign(c.Id, other.Id), check.Equals, gorm.ErrRecordNotFound)
	got, err := GetCampaign(c.Id, c.OrganizationId)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(got.Anonymized(), check.Equals, false)
	ch.Assert(got.Results[0].Email, check.Not(check.Equals), "anonymized-"+got.Results[0].RId)
}

func (s *ModelsSuite) TestAnonymousCampaignIsScrubbedOnComplete(ch *check.C) {
	c := s.createCampaignDependencies(ch)
	c.ScrubOnComplete = true
	// A client cannot mark a new campaign as already anonymized.
	now := time.Now()
	c.ScrubbedDate = &now
	ch.Assert(PostCampaign(&c, c.UserId), check.Equals, nil)

	got, err := GetCampaign(c.Id, c.OrganizationId)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(got.ScrubOnComplete, check.Equals, true)
	ch.Assert(got.Anonymized(), check.Equals, false)
	ch.Assert(got.Results[0].Email, check.Equals, "test1@example.com")

	ch.Assert(CompleteCampaign(c.Id, c.OrganizationId), check.Equals, nil)
	got, err = GetCampaign(c.Id, c.OrganizationId)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(got.Anonymized(), check.Equals, true)
	ch.Assert(strings.Contains(rawDump(ch, c.Id), "@example.com"), check.Equals, false)

	summary, err := GetCampaignSummary(c.Id, c.OrganizationId)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(summary.ScrubbedDate, check.NotNil)
	ch.Assert(summary.ScrubOnComplete, check.Equals, true)
}

func (s *ModelsSuite) TestAnonymizedCampaignsOnlyCountInTotals(ch *check.C) {
	named := s.createCampaign(ch)
	oid := named.OrganizationId
	anonymous := s.createCampaignDependencies(ch)
	anonymous.Name = "Anonymous campaign"
	anonymous.ScrubOnComplete = true
	ch.Assert(PostCampaign(&anonymous, anonymous.UserId), check.Equals, nil)
	for _, cid := range []int64{named.Id, anonymous.Id} {
		ch.Assert(db.Table("results").Where("campaign_id = ?", cid).
			Updates(map[string]interface{}{"status": EventSent, "position": "Finance"}).Error, check.Equals, nil)
		ch.Assert(db.Table("results").Where("campaign_id = ? AND email = ?", cid, "test1@example.com").
			Update("status", EventDataSubmit).Error, check.Equals, nil)
	}
	ch.Assert(CompleteCampaign(anonymous.Id, oid), check.Equals, nil)

	a, err := GetOrganizationAnalytics(oid)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(a.Campaigns, check.Equals, int64(2))
	ch.Assert(a.AnonymizedCampaigns, check.Equals, int64(1))
	// Both campaigns are in the totals and in the department figures ...
	ch.Assert(a.Outcomes.Delivered, check.Equals, int64(8))
	ch.Assert(a.Outcomes.Submitted, check.Equals, int64(2))
	ch.Assert(len(a.Positions), check.Equals, 1)
	ch.Assert(a.Positions[0].Outcomes.Delivered, check.Equals, int64(8))
	// ... but only the named one says anything about a person.
	ch.Assert(a.People, check.Equals, 4)
	ch.Assert(a.Positions[0].People, check.Equals, 4)
	ch.Assert(a.Risk, check.Equals, RiskSummary{High: 1, Low: 3})
	for _, r := range a.Recipients {
		ch.Assert(strings.HasPrefix(r.Email, "anonymized"), check.Equals, false)
		ch.Assert(r.Campaigns, check.Equals, 1)
	}
	history, err := GetRecipientHistory("test1@example.com", oid)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(len(history), check.Equals, 1)
}

func (s *ModelsSuite) TestCampaignsToAutoComplete(ch *check.C) {
	c := s.createCampaignDependencies(ch)
	c.AutoCompleteAfterDays = 7
	ch.Assert(PostCampaign(&c, c.UserId), check.Equals, nil)
	manual := s.createCampaignDependencies(ch)
	manual.Name = "Manual campaign"
	manual.AutoCompleteAfterDays = -3
	ch.Assert(PostCampaign(&manual, manual.UserId), check.Equals, nil)
	stored, err := GetCampaign(manual.Id, manual.OrganizationId)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(stored.AutoCompleteAfterDays, check.Equals, 0)

	launch := c.LaunchDate
	due, err := GetCampaignsToAutoComplete(launch.AddDate(0, 0, 6))
	ch.Assert(err, check.Equals, nil)
	ch.Assert(len(due), check.Equals, 0)
	due, err = GetCampaignsToAutoComplete(launch.AddDate(0, 0, 7).Add(time.Minute))
	ch.Assert(err, check.Equals, nil)
	ch.Assert(len(due), check.Equals, 1)
	ch.Assert(due[0].Id, check.Equals, c.Id)
	ch.Assert(due[0].OrganizationId, check.Equals, c.OrganizationId)

	// The period starts at the send-by date when there is one.
	ch.Assert(db.Model(&Campaign{}).Where("id = ?", c.Id).Update("send_by_date", launch.AddDate(0, 0, 10)).Error, check.Equals, nil)
	due, err = GetCampaignsToAutoComplete(launch.AddDate(0, 0, 12))
	ch.Assert(err, check.Equals, nil)
	ch.Assert(len(due), check.Equals, 0)
	due, err = GetCampaignsToAutoComplete(launch.AddDate(0, 0, 18))
	ch.Assert(err, check.Equals, nil)
	ch.Assert(len(due), check.Equals, 1)

	// A completed campaign is not due again.
	ch.Assert(CompleteCampaign(c.Id, c.OrganizationId), check.Equals, nil)
	due, err = GetCampaignsToAutoComplete(launch.AddDate(1, 0, 0))
	ch.Assert(err, check.Equals, nil)
	ch.Assert(len(due), check.Equals, 0)
}
