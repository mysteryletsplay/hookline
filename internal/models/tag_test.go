package models

import (
	"fmt"

	check "gopkg.in/check.v1"
	"gorm.io/gorm"
)

func (s *ModelsSuite) TestNormalizeTagNames(c *check.C) {
	got := normalizeTagNames([]string{" zeta ", "Alpha", "", "alpha", "ZETA", "beta"})
	c.Assert(got, check.DeepEquals, []string{"Alpha", "beta", "zeta"})
}

// Tags are stored with the object, shared between kinds of objects, and a
// request without tags leaves them alone.
func (s *ModelsSuite) TestTagsOnObjects(c *check.C) {
	t := Template{Name: "Tagged", Subject: "s", Text: "t", UserId: 1, Tags: []string{"Finance", " q3 ", "finance"}}
	c.Assert(PostTemplate(&t), check.Equals, nil)
	c.Assert(t.Tags, check.DeepEquals, []string{"Finance", "q3"})
	oid := t.OrganizationId

	p := Page{Name: "Tagged page", HTML: "<html></html>", UserId: 1, Tags: []string{"FINANCE"}}
	c.Assert(PostPage(&p), check.Equals, nil)
	// The page reuses the existing tag, whatever the case.
	c.Assert(p.Tags, check.DeepEquals, []string{"Finance"})

	tags, err := GetTags(oid)
	c.Assert(err, check.Equals, nil)
	c.Assert(len(tags), check.Equals, 2)
	c.Assert(tags[0].Name, check.Equals, "Finance")
	c.Assert(tags[0].Count, check.Equals, int64(2))
	c.Assert(tags[1].Count, check.Equals, int64(1))

	// nil: an update from a client that does not know tags keeps them.
	got, err := GetTemplate(t.Id, oid)
	c.Assert(err, check.Equals, nil)
	c.Assert(got.Tags, check.DeepEquals, []string{"Finance", "q3"})
	got.Tags = nil
	c.Assert(PutTemplate(&got), check.Equals, nil)
	c.Assert(got.Tags, check.DeepEquals, []string{"Finance", "q3"})
	// An empty list removes them.
	got.Tags = []string{}
	c.Assert(PutTemplate(&got), check.Equals, nil)
	got, _ = GetTemplate(t.Id, oid)
	c.Assert(got.Tags, check.DeepEquals, []string{})

	// Lists carry the tags as well.
	pages, err := GetPages(oid)
	c.Assert(err, check.Equals, nil)
	c.Assert(pages[0].Tags, check.DeepEquals, []string{"Finance"})
	ids, err := TaggedIDs(TaggablePage, oid, []string{"finance", "unknown"})
	c.Assert(err, check.Equals, nil)
	c.Assert(ids, check.DeepEquals, map[int64]bool{p.Id: true})
	ids, _ = TaggedIDs(TaggableTemplate, oid, []string{"finance"})
	c.Assert(len(ids), check.Equals, 0)

	// Deleting the object detaches the tag and keeps it.
	c.Assert(DeletePage(p.Id, oid), check.Equals, nil)
	var links int64
	db.Model(&taggable{}).Count(&links)
	c.Assert(links, check.Equals, int64(0))
	tags, _ = GetTags(oid)
	c.Assert(len(tags), check.Equals, 2)
}

func (s *ModelsSuite) TestTagsOnGroupsProfilesAndCampaigns(c *check.C) {
	campaign := s.createCampaignDependencies(c)
	campaign.Tags = []string{"awareness-2026"}
	c.Assert(PostCampaign(&campaign, campaign.UserId), check.Equals, nil)
	oid := campaign.OrganizationId

	got, err := GetCampaign(campaign.Id, oid)
	c.Assert(err, check.Equals, nil)
	c.Assert(got.Tags, check.DeepEquals, []string{"awareness-2026"})
	summary, err := GetCampaignSummary(campaign.Id, oid)
	c.Assert(err, check.Equals, nil)
	c.Assert(summary.Tags, check.DeepEquals, []string{"awareness-2026"})
	summaries, _ := GetCampaignSummaries(oid)
	c.Assert(summaries.Campaigns[0].Tags, check.DeepEquals, []string{"awareness-2026"})

	tags, err := SetCampaignTags(campaign.Id, oid, []string{"b", "a"})
	c.Assert(err, check.Equals, nil)
	c.Assert(tags, check.DeepEquals, []string{"a", "b"})

	g, err := GetGroup(campaign.Groups[0].Id, oid)
	c.Assert(err, check.Equals, nil)
	g.Tags = []string{"staff"}
	c.Assert(PutGroup(&g), check.Equals, nil)
	gs, _ := GetGroupSummaries(oid)
	c.Assert(gs.Groups[0].Tags, check.DeepEquals, []string{"staff"})

	smtp, err := GetSMTP(campaign.SMTP.Id, oid)
	c.Assert(err, check.Equals, nil)
	smtp.Tags = []string{"relay"}
	c.Assert(PutSMTP(&smtp), check.Equals, nil)
	ss, _ := GetSMTPs(oid)
	c.Assert(ss[0].Tags, check.DeepEquals, []string{"relay"})

	c.Assert(DeleteCampaign(campaign.Id), check.Equals, nil)
	ids, _ := TaggedIDs(TaggableCampaign, oid, []string{"a", "b"})
	c.Assert(len(ids), check.Equals, 0)
}

// Two organizations can use the same tag name without sharing the tag, and
// neither can read, change or delete the other's.
func (s *ModelsSuite) TestTagsStayInTheirOrganization(c *check.C) {
	other := Organization{Name: "Other Org"}
	c.Assert(PostOrganization(&other), check.Equals, nil)

	mine := Template{Name: "Mine", Subject: "s", Text: "t", UserId: 1, Tags: []string{"shared-name"}}
	c.Assert(PostTemplate(&mine), check.Equals, nil)
	theirs := Template{Name: "Theirs", Subject: "s", Text: "t", OrganizationId: other.Id, Tags: []string{"shared-name", "secret-project"}}
	c.Assert(PostTemplate(&theirs), check.Equals, nil)
	oid := mine.OrganizationId
	c.Assert(oid, check.Not(check.Equals), other.Id)

	myTags, _ := GetTags(oid)
	c.Assert(len(myTags), check.Equals, 1)
	c.Assert(myTags[0].Count, check.Equals, int64(1))
	theirTags, _ := GetTags(other.Id)
	c.Assert(len(theirTags), check.Equals, 2)
	c.Assert(myTags[0].Id, check.Not(check.Equals), theirTags[1].Id)

	// Their tag is not there for us.
	_, err := GetTag(theirTags[0].Id, oid)
	c.Assert(err, check.Equals, gorm.ErrRecordNotFound)
	c.Assert(DeleteTag(theirTags[0].Id, oid), check.Equals, gorm.ErrRecordNotFound)
	hijack := Tag{Id: theirTags[0].Id, OrganizationId: oid, Name: "renamed"}
	c.Assert(PutTag(&hijack), check.Equals, nil) // updates no row
	after, _ := GetTags(other.Id)
	c.Assert(after[0].Name, check.Equals, theirTags[0].Name)

	// Filters and campaign tags do not cross either.
	ids, _ := TaggedIDs(TaggableTemplate, oid, []string{"secret-project", "shared-name"})
	c.Assert(ids, check.DeepEquals, map[int64]bool{mine.Id: true})
	_, err = SetCampaignTags(9999, oid, []string{"x"})
	c.Assert(err, check.Equals, gorm.ErrRecordNotFound)

	// Deleting our tag leaves theirs attached.
	c.Assert(DeleteTag(myTags[0].Id, oid), check.Equals, nil)
	got, _ := GetTemplate(theirs.Id, other.Id)
	c.Assert(got.Tags, check.DeepEquals, []string{"secret-project", "shared-name"})

	// Deleting an organization takes its tags along, and only its own.
	c.Assert(DeleteOrganization(other.Id), check.Equals, nil)
	var n int64
	db.Model(&Tag{}).Where("organization_id = ?", other.Id).Count(&n)
	c.Assert(n, check.Equals, int64(0))
	db.Model(&taggable{}).Count(&n)
	c.Assert(n, check.Equals, int64(0))
}

func (s *ModelsSuite) TestTagValidation(c *check.C) {
	oid := int64(1)
	c.Assert(PostTag(&Tag{OrganizationId: oid, Name: "  "}), check.Equals, ErrTagNameNotSpecified)
	c.Assert(PostTag(&Tag{OrganizationId: oid, Name: "x", Color: "red"}), check.Equals, ErrInvalidTagColor)
	tag := Tag{OrganizationId: oid, Name: "Finance", Color: "#ff8800"}
	c.Assert(PostTag(&tag), check.Equals, nil)
	c.Assert(PostTag(&Tag{OrganizationId: oid, Name: "finance"}), check.Equals, ErrNameInUse)
	second := Tag{OrganizationId: oid, Name: "HR"}
	c.Assert(PostTag(&second), check.Equals, nil)
	second.Name = "FINANCE"
	c.Assert(PutTag(&second), check.Equals, ErrNameInUse)
	tag.Name = "finance" // changing the case of the own name is fine
	c.Assert(PutTag(&tag), check.Equals, nil)

	many := []string{}
	for i := 0; i <= MaxTagsPerObject; i++ {
		many = append(many, fmt.Sprintf("tag-%d", i))
	}
	t := Template{Name: "Too many", Subject: "s", Text: "t", UserId: 1, Tags: many}
	c.Assert(PostTemplate(&t), check.Equals, ErrTooManyTags)
	// Nothing was created.
	_, err := GetTemplateByName("Too many", oid)
	c.Assert(err, check.Equals, gorm.ErrRecordNotFound)
}
