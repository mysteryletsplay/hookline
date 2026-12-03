package models

import (
	"time"

	check "gopkg.in/check.v1"
)

func (s *ModelsSuite) TestOrganizationAnalytics(ch *check.C) {
	c := s.createCampaign(ch)
	oid := c.OrganizationId
	// test1 submits data, test2 clicks, test3 opens and reports, test4 does
	// nothing.
	set := func(email, status string, reported bool) {
		ch.Assert(db.Table("results").Where("campaign_id = ? AND email = ?", c.Id, email).
			Updates(map[string]interface{}{"status": status, "reported": reported, "position": "Finance"}).Error, check.Equals, nil)
	}
	set("test1@example.com", EventDataSubmit, false)
	set("test2@example.com", EventClicked, false)
	set("test3@example.com", EventOpened, true)
	set("test4@example.com", EventSent, false)
	ch.Assert(db.Table("results").Where("campaign_id = ? AND email = ?", c.Id, "test4@example.com").
		Update("position", "").Error, check.Equals, nil)

	a, err := GetOrganizationAnalytics(oid)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(a.Campaigns, check.Equals, int64(1))
	ch.Assert(a.People, check.Equals, 4)
	ch.Assert(a.Outcomes, check.Equals, OutcomeCounts{Delivered: 4, NoReaction: 1, Opened: 1, Clicked: 1, Submitted: 1, Reported: 1})
	ch.Assert(a.Risk, check.Equals, RiskSummary{High: 1, Medium: 1, Low: 2})

	// Sorted by risk: the person who submitted data comes first.
	first := a.Recipients[0]
	ch.Assert(first.Email, check.Equals, "test1@example.com")
	ch.Assert(first.Risk, check.Equals, RiskHigh)
	ch.Assert(first.Action, check.Equals, ActionTrainNow)
	ch.Assert(first.TrainBy.Sub(*first.LastFailure), check.Equals, 14*24*time.Hour)
	ch.Assert(first.RetestOn.Sub(*first.LastFailure), check.Equals, 30*24*time.Hour)
	second := a.Recipients[1]
	ch.Assert(second.Risk, check.Equals, RiskMedium)
	ch.Assert(second.Action, check.Equals, ActionRefresher)
	last := a.Recipients[3]
	ch.Assert(last.Risk, check.Equals, RiskLow)
	ch.Assert(last.TrainBy, check.IsNil)
	ch.Assert(last.RetestOn.Sub(last.LastTested), check.Equals, 180*24*time.Hour)

	// Finance failed twice out of three and leads the position list.
	ch.Assert(len(a.Positions), check.Equals, 2)
	ch.Assert(a.Positions[0].Position, check.Equals, "Finance")
	ch.Assert(a.Positions[0].People, check.Equals, 3)
	ch.Assert(a.Positions[0].Risk, check.Equals, RiskHigh)
	ch.Assert(a.Positions[1].Position, check.Equals, unspecifiedPositionLabel)
	ch.Assert(a.Positions[1].Risk, check.Equals, RiskLow)

	// Another organization sees none of it.
	other, err := GetOrganizationAnalytics(oid + 1000)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(other.People, check.Equals, 0)
	ch.Assert(other.Outcomes.Delivered, check.Equals, int64(0))

	// A second failure in a later campaign makes a repeat offender.
	c2 := s.createCampaign(ch)
	ch.Assert(db.Table("results").Where("campaign_id = ? AND email = ?", c2.Id, "test2@example.com").
		Update("status", EventClicked).Error, check.Equals, nil)
	a, err = GetOrganizationAnalytics(oid)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(a.Risk.High, check.Equals, 2)
}
