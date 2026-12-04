package models

/*
Design:

HookLine implements Role-Based-Access-Control (RBAC) to control access to
certain resources, layered on top of a multi-tenant hierarchy:

	Organization  →  User(s)
	Organization  →  Campaign(s) / Group(s) / Template(s) / Page(s) / Sending Profile(s)

Every user belongs to exactly one Organization. Four roles exist:

* Super Admin - Global role. Can manage ALL organizations (create, rename,
  delete) and, within any of them, everything an Org Admin can do. Super
  Admins are the only role with the manage_organizations permission.
* Org Admin   - Scoped to the user's own Organization. Can manage all users,
  campaigns, groups, templates, pages, and sending profiles that belong to
  OTHER users within the same Organization (not other organizations). This
  reuses the historical "admin" role slug for backwards compatibility with
  existing GoPhish-derived databases, now interpreted as org-scoped rather
  than instance-global.
* User        - Can create, manage, and view their own objects and
  campaigns only (unchanged from upstream GoPhish).

* Auditor     - Read-only. Can view the campaigns, results, reports and
  exports of the user's own Organization, and change nothing but the own
  password. Sending-profile and mailbox credentials are not shown.

Each role maps to one or more permissions, making it easy to add more granular
permissions over time.

This is supported through a simple API on a user object,
`HasPermission(Permission)`, which returns a boolean and an error.
This API checks the role associated with the user to see if that role has the
requested permission. Because the super_admin role is granted every
permission (including the org-admin ones) via the role_permissions table,
existing `HasPermission(PermissionModifySystem)` checks throughout the
codebase transparently also authorize super admins — no call site changes
are required for that part of the hierarchy.

Campaigns, groups, templates, pages and sending profiles are owned by the
Organization (see tenant.go): every member works on the same objects. The
API resolves the organization a request works in once, in
middleware.RequireAPIKey — the caller's own, or for a Super Admin the one
named in the X-Organization-Id header — and every handler scopes its
queries to it.
*/

const (
	// RoleSuperAdmin is used for HookLine instance administrators. Users with
	// this role can manage every organization and, within any of them,
	// everything an Org Admin can do.
	RoleSuperAdmin = "super_admin"
	// RoleAdmin is used for organization administrators (historical slug
	// "admin", kept for compatibility with GoPhish-derived databases). Users
	// with this role can manage all objects belonging to other users within
	// their OWN organization, as well as that organization's settings.
	RoleAdmin = "admin"
	// RoleUser is used for standard HookLine users. Users with this role can
	// create, manage, and view their own objects and campaigns.
	RoleUser = "user"

	// RoleAuditor is used for read-only accounts. Users with this role can
	// view the campaigns, results and reports of their own organization and
	// change nothing: the role holds view_objects only.
	RoleAuditor = "auditor"

	// PermissionManageOrganizations determines if a role can create, modify,
	// or delete organizations, and act across organizations it does not
	// itself belong to. Only Super Admins hold this permission.
	PermissionManageOrganizations = "manage_organizations"
	// PermissionViewObjects determines if a role can view standard HookLine
	// objects such as campaigns, groups, landing pages, etc.
	PermissionViewObjects = "view_objects"
	// PermissionModifyObjects determines if a role can create and modify
	// standard HookLine objects.
	PermissionModifyObjects = "modify_objects"
	// PermissionModifySystem determines if a role can manage system-level
	// configuration. Within the multi-tenant model, this is granted to both
	// Org Admins (scoped to their own organization) and Super Admins
	// (unscoped); callers that need to distinguish the two must additionally
	// check PermissionManageOrganizations.
	PermissionModifySystem = "modify_system"
)

// Role represents a user role within Gophish. Each user has a single role
// which maps to a set of permissions.
type Role struct {
	ID          int64        `json:"-"`
	Slug        string       `json:"slug"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Permissions []Permission `json:"-" gorm:"many2many:role_permissions;"`
}

// Permission determines what a particular role can do. Each role may have one
// or more permissions.
type Permission struct {
	ID          int64  `json:"id"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// GetRoleBySlug returns a role that can be assigned to a user.
func GetRoleBySlug(slug string) (Role, error) {
	role := Role{}
	err := db.Where("slug=?", slug).First(&role).Error
	return role, err
}

// HasPermission checks to see if the user has a role with the requested
// permission.
func (u *User) HasPermission(slug string) (bool, error) {
	perm := []Permission{}
	err := db.Model(&Role{ID: u.RoleID}).Where("slug=?", slug).Association("Permissions").Find(&perm)
	if err != nil {
		return false, err
	}
	// Gorm doesn't return an ErrRecordNotFound whe scanning into a slice, so
	// we need to check the length (ref jinzhu/gorm#228)
	if len(perm) == 0 {
		return false, nil
	}
	return true, nil
}

// IsSuperAdmin is a convenience wrapper that checks whether the user holds
// the manage_organizations permission, i.e. whether they are a Super Admin
// able to act across every organization rather than just their own.
func (u *User) IsSuperAdmin() (bool, error) {
	return u.HasPermission(PermissionManageOrganizations)
}
