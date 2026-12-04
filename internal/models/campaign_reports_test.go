package models

import (
	check "gopkg.in/check.v1"
)

func (s *ModelsSuite) TestGetCampaignStatsByPosition(c *check.C) {
	campaign := s.createCampaignDependencies(c)
	campaign.Groups[0].Targets[0].Position = "Finance"
	campaign.Groups[0].Targets[1].Position = "Finance"
	campaign.Groups[0].Targets[2].Position = "Engineering"
	// Targets[3] is left with no Position set.
	c.Assert(PutGroup(&campaign.Groups[0]), check.Equals, nil)

	c.Assert(PostCampaign(&campaign, campaign.UserId), check.Equals, nil)
	campaign, err := GetCampaign(campaign.Id, campaign.UserId)
	c.Assert(err, check.Equals, nil)

	// Mark one Finance recipient as having clicked, and the Engineering
	// recipient as having opened, so the breakdown has something to show.
	for i := range campaign.Results {
		r := campaign.Results[i]
		switch r.Position {
		case "Finance":
			if r.Email == "test1@example.com" {
				c.Assert(r.HandleClickedLink(EventDetails{}), check.Equals, nil)
			}
		case "Engineering":
			c.Assert(r.HandleEmailOpened(EventDetails{}), check.Equals, nil)
		}
	}

	stats, err := GetCampaignStatsByPosition(campaign.Id, campaign.UserId)
	c.Assert(err, check.Equals, nil)
	byPosition := map[string]PositionStats{}
	for _, ps := range stats {
		byPosition[ps.Position] = ps
	}

	c.Assert(byPosition["Engineering"].Stats.Total, check.Equals, int64(1))
	c.Assert(byPosition["Engineering"].Stats.OpenedEmail, check.Equals, int64(1))
	c.Assert(byPosition["Engineering"].Stats.ClickedLink, check.Equals, int64(0))

	c.Assert(byPosition["Finance"].Stats.Total, check.Equals, int64(2))
	c.Assert(byPosition["Finance"].Stats.ClickedLink, check.Equals, int64(1))
	// Clicking implies the email was opened too.
	c.Assert(byPosition["Finance"].Stats.OpenedEmail, check.Equals, int64(1))

	c.Assert(byPosition[unspecifiedPositionLabel].Stats.Total, check.Equals, int64(1))

	// Verify ownership is enforced - a different user ID should fail.
	_, err = GetCampaignStatsByPosition(campaign.Id, campaign.UserId+1)
	c.Assert(err, check.Not(check.Equals), nil)
}

func (s *ModelsSuite) TestGetRecipientHistory(c *check.C) {
	campaign1 := s.createCampaign(c)

	campaign2Deps := s.createCampaignDependencies(c, "Second campaign subject")
	campaign2Deps.Name = "Second campaign"
	c.Assert(PostCampaign(&campaign2Deps, campaign2Deps.UserId), check.Equals, nil)
	campaign2, err := GetCampaign(campaign2Deps.Id, campaign2Deps.UserId)
	c.Assert(err, check.Equals, nil)

	// test1@example.com clicked in campaign1, but never interacted in campaign2.
	for i := range campaign1.Results {
		if campaign1.Results[i].Email == "test1@example.com" {
			c.Assert(campaign1.Results[i].HandleClickedLink(EventDetails{}), check.Equals, nil)
			c.Assert(campaign1.Results[i].HandleAttachmentOpened(EventDetails{}), check.Equals, nil)
		}
	}

	history, err := GetRecipientHistory("test1@example.com", campaign1.UserId)
	c.Assert(err, check.Equals, nil)
	c.Assert(len(history), check.Equals, 2)

	byCampaign := map[int64]RecipientHistoryEntry{}
	for _, h := range history {
		byCampaign[h.CampaignId] = h
	}
	c.Assert(byCampaign[campaign1.Id].Status, check.Equals, EventClicked)
	c.Assert(byCampaign[campaign1.Id].AttachmentOpened, check.Equals, true)
	c.Assert(byCampaign[campaign2.Id].AttachmentOpened, check.Equals, false)
	c.Assert(byCampaign[campaign1.Id].CampaignName, check.Equals, campaign1.Name)
	// campaign2 wasn't given a future LaunchDate, so its results start out
	// "Sending" (not yet actually sent, since no worker is running here).
	c.Assert(byCampaign[campaign2.Id].Status, check.Equals, StatusSending)

	// A recipient nobody targeted has no history.
	none, err := GetRecipientHistory("nobody@example.com", campaign1.UserId)
	c.Assert(err, check.Equals, nil)
	c.Assert(len(none), check.Equals, 0)
}
