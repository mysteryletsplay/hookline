package models

import (
	"github.com/jinzhu/gorm"
	"gopkg.in/check.v1"
)

func (s *ModelsSuite) TestGetUserExists(c *check.C) {
	u, err := GetUser(1)
	c.Assert(err, check.Equals, nil)
	c.Assert(u.Username, check.Equals, "admin")
}

func (s *ModelsSuite) TestGetUserByUsernameWithExistingUser(c *check.C) {
	u, err := GetUserByUsername("admin")
	c.Assert(err, check.Equals, nil)
	c.Assert(u.Username, check.Equals, "admin")
}

func (s *ModelsSuite) TestGetUserDoesNotExist(c *check.C) {
	u, err := GetUser(100)
	c.Assert(err, check.Equals, gorm.ErrRecordNotFound)
	c.Assert(u.Username, check.Equals, "")
}

func (s *ModelsSuite) TestGetUserByAPIKeyWithExistingAPIKey(c *check.C) {
	u, err := GetUser(1)
	c.Assert(err, check.Equals, nil)

	got, err := GetUserByAPIKey(u.ApiKey)
	c.Assert(err, check.Equals, nil)
	c.Assert(got.Id, check.Equals, u.Id)
}

func (s *ModelsSuite) TestGetUserByAPIKeyWithNotExistingAPIKey(c *check.C) {
	u, err := GetUser(1)
	c.Assert(err, check.Equals, nil)

	u, err = GetUserByAPIKey(u.ApiKey + "test")
	c.Assert(err, check.Equals, gorm.ErrRecordNotFound)
	c.Assert(u.Username, check.Equals, "")
}

func (s *ModelsSuite) TestGetUserByUsernameWithNotExistingUser(c *check.C) {
	u, err := GetUserByUsername("test user does not exist")
	c.Assert(err, check.Equals, gorm.ErrRecordNotFound)
	c.Assert(u.Username, check.Equals, "")
}

func (s *ModelsSuite) TestPutUser(c *check.C) {
	u, _ := GetUser(1)
	u.Username = "admin_changed"
	err := PutUser(&u)
	c.Assert(err, check.Equals, nil)
	u, err = GetUser(1)
	c.Assert(err, check.Equals, nil)
	c.Assert(u.Username, check.Equals, "admin_changed")
}

func (s *ModelsSuite) TestGeneratedAPIKey(c *check.C) {
	u, err := GetUser(1)
	c.Assert(err, check.Equals, nil)
	c.Assert(u.ApiKey, check.Not(check.Equals), "12345678901234567890123456789012")
}

func (s *ModelsSuite) verifyRoleCount(c *check.C, roleID, expected int64) {
	var adminCount int64
	err := db.Model(&User{}).Where("role_id=?", roleID).Count(&adminCount).Error
	c.Assert(err, check.Equals, nil)
	c.Assert(adminCount, check.Equals, expected)
}

func (s *ModelsSuite) TestDeleteLastAdmin(c *check.C) {
	// The bootstrap user (id 1) is a Super Admin, not an org Admin, under
	// the multi-tenant model — so we create two fresh Admin-role users here
	// rather than assuming id 1 holds the Admin role.
	role, err := GetRoleBySlug(RoleAdmin)
	c.Assert(err, check.Equals, nil)
	firstAdmin := User{
		Username:       "first-admin",
		Hash:           "123456",
		ApiKey:         "1234561",
		Role:           role,
		RoleID:         role.ID,
		OrganizationId: 1,
	}
	err = PutUser(&firstAdmin)
	c.Assert(err, check.Equals, nil)
	secondAdmin := User{
		Username:       "second-admin",
		Hash:           "123456",
		ApiKey:         "1234562",
		Role:           role,
		RoleID:         role.ID,
		OrganizationId: 1,
	}
	err = PutUser(&secondAdmin)
	c.Assert(err, check.Equals, nil)

	// Ensure that there are two admins
	s.verifyRoleCount(c, role.ID, 2)

	// Delete the first admin - this should work since we have more
	// than one current admin.
	err = DeleteUser(firstAdmin.Id)
	c.Assert(err, check.Equals, nil)

	// Verify that we now have one admin
	s.verifyRoleCount(c, role.ID, 1)

	// With the Super Admin gone (simulated here; the API never allows it),
	// the remaining admin is the last account able to administer HookLine
	// and must not be removable.
	superAdminRole, err := GetRoleBySlug(RoleSuperAdmin)
	c.Assert(err, check.Equals, nil)
	userRole, err := GetRoleBySlug(RoleUser)
	c.Assert(err, check.Equals, nil)
	err = db.Model(&User{}).Where("role_id=?", superAdminRole.ID).UpdateColumn("role_id", userRole.ID).Error
	c.Assert(err, check.Equals, nil)
	err = DeleteUser(secondAdmin.Id)
	c.Assert(err, check.Equals, ErrModifyingOnlyAdmin)
	s.verifyRoleCount(c, role.ID, 1)

	// Once a Super Admin exists again, the last org Admin is an ordinary
	// account: the Super Admin can still administer everything.
	err = db.Model(&User{}).Where("id=?", 1).UpdateColumn("role_id", superAdminRole.ID).Error
	c.Assert(err, check.Equals, nil)
	err = DeleteUser(secondAdmin.Id)
	c.Assert(err, check.Equals, nil)
	s.verifyRoleCount(c, role.ID, 0)
}

func (s *ModelsSuite) TestDeleteLastSuperAdmin(c *check.C) {
	// The bootstrap user (id 1) is the only Super Admin at suite setup.
	role, err := GetRoleBySlug(RoleSuperAdmin)
	c.Assert(err, check.Equals, nil)
	s.verifyRoleCount(c, role.ID, 1)

	newSuperAdmin := User{
		Username:       "new-super-admin",
		Hash:           "123456",
		ApiKey:         "12345sa",
		Role:           role,
		RoleID:         role.ID,
		OrganizationId: 1,
	}
	err = PutUser(&newSuperAdmin)
	c.Assert(err, check.Equals, nil)

	// Ensure that there are two super admins
	s.verifyRoleCount(c, role.ID, 2)

	// Delete the newly created super admin - this should work since we have
	// more than one current super admin.
	err = DeleteUser(newSuperAdmin.Id)
	c.Assert(err, check.Equals, nil)

	// Verify that we now have one super admin
	s.verifyRoleCount(c, role.ID, 1)

	// Try to delete the last super admin (the bootstrap user, id 1) - this
	// should fail since we always want at least one super admin able to
	// manage every organization.
	err = DeleteUser(1)
	c.Assert(err, check.Equals, ErrModifyingOnlySuperAdmin)

	// Verify that the super admin wasn't deleted
	s.verifyRoleCount(c, role.ID, 1)
}
