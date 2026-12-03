package models

// Campaigns, groups, templates, landing pages and sending profiles belong
// to an Organization (the tenant), not to the individual user that created
// them: every member of an organization works on the same set of objects,
// and a Super Admin can work inside any organization. The user_id column on
// those tables only records who created the object.

// resolveOrganization fills in *orgID from the creating user's own
// organization when the caller did not set one. API handlers always set the
// organization explicitly (it may differ from the user's own when a Super
// Admin works inside another organization); this fallback keeps internal
// callers from ever storing an object that belongs to no organization.
func resolveOrganization(orgID *int64, uid int64) error {
	if *orgID != 0 {
		return nil
	}
	u, err := GetUser(uid)
	if err != nil {
		return err
	}
	*orgID = u.OrganizationId
	return nil
}

// organizationTables are the tables whose rows are owned by an organization.
var organizationTables = []string{"campaigns", "groups", "templates", "pages", "smtp"}
