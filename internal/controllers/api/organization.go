package api

import (
	"encoding/json"
	"github.com/hookline/hookline/internal/audit"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	ctx "github.com/hookline/hookline/internal/context"
	log "github.com/hookline/hookline/internal/logger"
	"github.com/hookline/hookline/internal/models"
)

// Organizations contains functions to retrieve every organization (GET) or
// create a new one (POST). Both require the manage_organizations
// permission (Super Admin) — the route this is mounted on in server.go is
// wrapped with mid.RequirePermission(models.PermissionManageOrganizations),
// so by the time this handler runs the caller is already known to be a
// Super Admin.
func (as *Server) Organizations(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		orgs, err := models.GetOrganizations()
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
			return
		}
		JSONResponse(w, orgs, http.StatusOK)
	case "POST":
		org := models.Organization{}
		if err := json.NewDecoder(r.Body).Decode(&org); err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "Invalid JSON structure"}, http.StatusBadRequest)
			return
		}
		if err := models.PostOrganization(&org); err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusBadRequest)
			return
		}
		log.Infof("Created organization %q (%s)", org.Name, org.Slug)
		recordIn(r, org.Id, audit.EventOrganizationCreated, organizationTarget(org), nil)
		JSONResponse(w, org, http.StatusCreated)
	}
}

// Organization contains functions to retrieve, modify, or delete a single
// organization by id. Like Organizations, this route is gated on the
// manage_organizations permission.
func (as *Server) Organization(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseInt(vars["id"], 0, 64)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "Invalid organization ID"}, http.StatusBadRequest)
		return
	}
	existing, err := models.GetOrganization(id)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "Organization not found"}, http.StatusNotFound)
		return
	}
	switch r.Method {
	case "GET":
		JSONResponse(w, existing, http.StatusOK)
	case "PUT":
		update := models.Organization{}
		if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "Invalid JSON structure"}, http.StatusBadRequest)
			return
		}
		before := existing
		existing.Name = update.Name
		if update.Slug != "" {
			existing.Slug = update.Slug
		}
		if err := models.PutOrganization(&existing); err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusBadRequest)
			return
		}
		recordIn(r, existing.Id, audit.EventOrganizationModified, organizationTarget(existing), map[string]any{
			"name": map[string]string{"from": before.Name, "to": existing.Name},
			"slug": map[string]string{"from": before.Slug, "to": existing.Slug}})
		JSONResponse(w, existing, http.StatusOK)
	case "DELETE":
		if err := models.DeleteOrganization(id); err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusBadRequest)
			return
		}
		log.Infof("Deleted organization %q (%s)", existing.Name, existing.Slug)
		recordIn(r, existing.Id, audit.EventOrganizationDeleted, organizationTarget(existing), nil)
		JSONResponse(w, models.Response{Success: true, Message: "Organization deleted successfully!"}, http.StatusOK)
	}
}

// CurrentOrganization returns the organization that the requesting user
// belongs to. Unlike Organizations/Organization above, this has no
// manage_organizations gate — any authenticated user may look up their own
// organization (e.g. for display in the frontend), but never anyone else's
// via this route.
func (as *Server) CurrentOrganization(w http.ResponseWriter, r *http.Request) {
	org, err := models.GetOrganization(ctx.Get(r, "organization_id").(int64))
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "Organization not found"}, http.StatusNotFound)
		return
	}
	JSONResponse(w, org, http.StatusOK)
}

// OrganizationsOverview returns the key figures of every organization, for
// the instance-wide overview. The route is gated on the
// manage_organizations permission.
func (as *Server) OrganizationsOverview(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}
	overview, err := models.GetOrganizationsOverview()
	if err != nil {
		log.Error(err)
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
		return
	}
	JSONResponse(w, overview, http.StatusOK)
}
