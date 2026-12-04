package models

import (
	"errors"
	"strings"
)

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

// ErrNameInUse is returned when a template, landing page, sending profile or
// group is saved under a name another one in the organization already has.
var ErrNameInUse = errors.New("Name already in use")

// nameConflict turns the database's unique-index violation on
// (organization_id, name) into ErrNameInUse. The API checks the name before
// it saves, but only the index holds when two requests arrive together.
func nameConflict(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	// SQLite: "UNIQUE constraint failed: templates.organization_id, templates.name"
	// MySQL:  "Error 1062 (23000): Duplicate entry '1-Name' for key 'templates.idx_templates_organization_name'"
	if strings.Contains(msg, "UNIQUE constraint failed") && strings.Contains(msg, ".name") {
		return ErrNameInUse
	}
	if strings.Contains(msg, "Duplicate entry") && strings.Contains(msg, "_organization_name") {
		return ErrNameInUse
	}
	return err
}
