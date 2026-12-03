package models

import (
	"github.com/jinzhu/gorm"
	"gopkg.in/check.v1"
)

func (s *ModelsSuite) TestGetDefaultOrganization(c *check.C) {
	o, err := GetDefaultOrganization()
	c.Assert(err, check.Equals, nil)
	c.Assert(o.Slug, check.Equals, DefaultOrganizationSlug)
	c.Assert(o.Name, check.Equals, "Default Organization")
}

func (s *ModelsSuite) TestBootstrapUserBelongsToDefaultOrganization(c *check.C) {
	u, err := GetUser(1)
	c.Assert(err, check.Equals, nil)
	defaultOrg, err := GetDefaultOrganization()
	c.Assert(err, check.Equals, nil)
	c.Assert(u.OrganizationId, check.Equals, defaultOrg.Id)
}

func (s *ModelsSuite) TestBootstrapUserIsSuperAdmin(c *check.C) {
	u, err := GetUser(1)
	c.Assert(err, check.Equals, nil)
	isSuperAdmin, err := u.IsSuperAdmin()
	c.Assert(err, check.Equals, nil)
	c.Assert(isSuperAdmin, check.Equals, true)
}

func (s *ModelsSuite) TestPostOrganization(c *check.C) {
	o := Organization{Name: "Acme Corp"}
	err := PostOrganization(&o)
	c.Assert(err, check.Equals, nil)
	c.Assert(o.Id, check.Not(check.Equals), int64(0))
	c.Assert(o.Slug, check.Equals, "acme-corp")
	c.Assert(o.CreatedDate.IsZero(), check.Equals, false)
}

func (s *ModelsSuite) TestPostOrganizationEmptyName(c *check.C) {
	o := Organization{}
	err := PostOrganization(&o)
	c.Assert(err, check.Equals, ErrOrganizationNameEmpty)
}

func (s *ModelsSuite) TestPostOrganizationDuplicateSlug(c *check.C) {
	o1 := Organization{Name: "Acme Corp"}
	c.Assert(PostOrganization(&o1), check.Equals, nil)

	o2 := Organization{Name: "Acme Corp"}
	err := PostOrganization(&o2)
	c.Assert(err, check.Equals, ErrOrganizationSlugTaken)
}

func (s *ModelsSuite) TestGetOrganizationBySlug(c *check.C) {
	o := Organization{Name: "Widgets Inc"}
	c.Assert(PostOrganization(&o), check.Equals, nil)

	got, err := GetOrganizationBySlug("widgets-inc")
	c.Assert(err, check.Equals, nil)
	c.Assert(got.Id, check.Equals, o.Id)
}

func (s *ModelsSuite) TestGetOrganizationDoesNotExist(c *check.C) {
	_, err := GetOrganization(999999)
	c.Assert(err, check.Equals, gorm.ErrRecordNotFound)
}

func (s *ModelsSuite) TestPutOrganizationRename(c *check.C) {
	o := Organization{Name: "Old Name"}
	c.Assert(PostOrganization(&o), check.Equals, nil)

	o.Name = "New Name"
	o.Slug = "new-name"
	err := PutOrganization(&o)
	c.Assert(err, check.Equals, nil)

	got, err := GetOrganization(o.Id)
	c.Assert(err, check.Equals, nil)
	c.Assert(got.Name, check.Equals, "New Name")
	c.Assert(got.Slug, check.Equals, "new-name")
}

func (s *ModelsSuite) TestDeleteOrganizationRefusesDefault(c *check.C) {
	defaultOrg, err := GetDefaultOrganization()
	c.Assert(err, check.Equals, nil)
	err = DeleteOrganization(defaultOrg.Id)
	c.Assert(err, check.Equals, ErrOrganizationIsDefault)
}

func (s *ModelsSuite) TestDeleteOrganizationRefusesNonEmpty(c *check.C) {
	o := Organization{Name: "Has Users Inc"}
	c.Assert(PostOrganization(&o), check.Equals, nil)

	role, err := GetRoleBySlug(RoleUser)
	c.Assert(err, check.Equals, nil)
	u := User{
		Username:       "org-member",
		Hash:           "123456",
		ApiKey:         "org-member-key",
		Role:           role,
		RoleID:         role.ID,
		OrganizationId: o.Id,
	}
	c.Assert(PutUser(&u), check.Equals, nil)

	err = DeleteOrganization(o.Id)
	c.Assert(err, check.Equals, ErrOrganizationNotEmpty)
}

func (s *ModelsSuite) TestDeleteOrganizationSucceedsWhenEmpty(c *check.C) {
	o := Organization{Name: "Empty Org"}
	c.Assert(PostOrganization(&o), check.Equals, nil)

	err := DeleteOrganization(o.Id)
	c.Assert(err, check.Equals, nil)

	_, err = GetOrganization(o.Id)
	c.Assert(err, check.Equals, gorm.ErrRecordNotFound)
}

func (s *ModelsSuite) TestGetUsersByOrganization(c *check.C) {
	o := Organization{Name: "Scoped Org"}
	c.Assert(PostOrganization(&o), check.Equals, nil)

	role, err := GetRoleBySlug(RoleUser)
	c.Assert(err, check.Equals, nil)
	u := User{
		Username:       "scoped-user",
		Hash:           "123456",
		ApiKey:         "scoped-user-key",
		Role:           role,
		RoleID:         role.ID,
		OrganizationId: o.Id,
	}
	c.Assert(PutUser(&u), check.Equals, nil)

	us, err := GetUsersByOrganization(o.Id)
	c.Assert(err, check.Equals, nil)
	c.Assert(len(us), check.Equals, 1)
	c.Assert(us[0].Username, check.Equals, "scoped-user")

	// The bootstrap user (org 1, the default org) must not leak into an
	// unrelated organization's user list.
	defaultOrg, err := GetDefaultOrganization()
	c.Assert(err, check.Equals, nil)
	c.Assert(o.Id, check.Not(check.Equals), defaultOrg.Id)
}

func (s *ModelsSuite) TestSlugify(c *check.C) {
	c.Assert(Slugify("Acme Corp"), check.Equals, "acme-corp")
	c.Assert(Slugify("  Weird!! Name__with---stuff  "), check.Equals, "weird-name-with-stuff")
	c.Assert(Slugify("already-a-slug"), check.Equals, "already-a-slug")
}
