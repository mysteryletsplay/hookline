package api

import (
	"net/http"

	"github.com/hookline/hookline/internal/audit"
	ctx "github.com/hookline/hookline/internal/context"
	"github.com/hookline/hookline/internal/models"
)

// auditActor describes a user for the audit log.
func auditActor(u models.User) *audit.Actor {
	return &audit.Actor{ID: u.Id, Username: u.Username, Role: u.Role.Slug}
}

// record writes an audit entry for an authenticated request: the actor is
// the caller and the organization is the one the caller works in.
func record(r *http.Request, event string, target *audit.Target, details map[string]any) {
	e := audit.Event{
		Event:    event,
		Outcome:  audit.OutcomeSuccess,
		Target:   target,
		Details:  details,
		SourceIP: audit.SourceIP(r),
	}
	if u, ok := ctx.Get(r, "user").(models.User); ok {
		e.Actor = auditActor(u)
	}
	if oid, ok := ctx.Get(r, "organization_id").(int64); ok {
		e.OrganizationID = oid
	}
	audit.Record(e)
}

// recordIn is record for an action on an object of a known organization,
// which is not always the one the caller works in (a Super Admin editing a
// user or an organization from the overview).
func recordIn(r *http.Request, oid int64, event string, target *audit.Target, details map[string]any) {
	e := audit.Event{
		Event:          event,
		Outcome:        audit.OutcomeSuccess,
		OrganizationID: oid,
		Target:         target,
		Details:        details,
		SourceIP:       audit.SourceIP(r),
	}
	if u, ok := ctx.Get(r, "user").(models.User); ok {
		e.Actor = auditActor(u)
	}
	audit.Record(e)
}

func userTarget(u models.User) *audit.Target {
	return &audit.Target{Type: "user", ID: u.Id, Name: u.Username}
}

func campaignTarget(id int64, name string) *audit.Target {
	return &audit.Target{Type: "campaign", ID: id, Name: name}
}

func organizationTarget(o models.Organization) *audit.Target {
	return &audit.Target{Type: "organization", ID: o.Id, Name: o.Name}
}

// canModifyObjects reports whether the caller may change objects. Accounts
// that cannot (the auditor role) are not shown stored credentials.
func canModifyObjects(r *http.Request) bool {
	u, ok := ctx.Get(r, "user").(models.User)
	if !ok {
		return false
	}
	access, err := u.HasPermission(models.PermissionModifyObjects)
	return err == nil && access
}
