package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	ctx "github.com/hookline/hookline/internal/context"
	log "github.com/hookline/hookline/internal/logger"
	"github.com/hookline/hookline/internal/models"
	"gorm.io/gorm"
)

// tagErrorStatus maps a failed tag save to its HTTP status.
func tagErrorStatus(err error) int {
	switch {
	case errors.Is(err, models.ErrNameInUse):
		return http.StatusConflict
	case errors.Is(err, models.ErrTagNameNotSpecified), errors.Is(err, models.ErrTagNameTooLong),
		errors.Is(err, models.ErrInvalidTagColor), errors.Is(err, models.ErrTooManyTags):
		return http.StatusBadRequest
	case errors.Is(err, gorm.ErrRecordNotFound):
		return http.StatusNotFound
	}
	return http.StatusInternalServerError
}

// Tags handles /api/tags/: the tags of the organization the caller works
// in. Ported from Gophish-NG.
func (as *Server) Tags(w http.ResponseWriter, r *http.Request) {
	oid := ctx.Get(r, "organization_id").(int64)
	switch r.Method {
	case "GET":
		tags, err := models.GetTags(oid)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "Error reading tags"}, http.StatusInternalServerError)
			return
		}
		JSONResponse(w, tags, http.StatusOK)
	case "POST":
		t := models.Tag{}
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "Invalid JSON structure"}, http.StatusBadRequest)
			return
		}
		// The id and the organization never come from the client.
		t.Id = 0
		t.OrganizationId = oid
		if err := models.PostTag(&t); err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, tagErrorStatus(err))
			return
		}
		JSONResponse(w, t, http.StatusCreated)
	default:
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
	}
}

// Tag handles /api/tags/{id}.
func (as *Server) Tag(w http.ResponseWriter, r *http.Request) {
	oid := ctx.Get(r, "organization_id").(int64)
	id, _ := strconv.ParseInt(mux.Vars(r)["id"], 0, 64)
	t, err := models.GetTag(id, oid)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "Tag not found"}, http.StatusNotFound)
		return
	}
	switch r.Method {
	case "GET":
		JSONResponse(w, t, http.StatusOK)
	case "PUT":
		payload := models.Tag{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "Invalid JSON structure"}, http.StatusBadRequest)
			return
		}
		// Only name and color can change.
		t.Name = payload.Name
		t.Color = payload.Color
		if err := models.PutTag(&t); err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, tagErrorStatus(err))
			return
		}
		JSONResponse(w, t, http.StatusOK)
	case "DELETE":
		if err := models.DeleteTag(id, oid); err != nil {
			log.Error(err)
			JSONResponse(w, models.Response{Success: false, Message: "Error deleting tag"}, http.StatusInternalServerError)
			return
		}
		JSONResponse(w, models.Response{Success: true, Message: "Tag deleted successfully!"}, http.StatusOK)
	default:
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
	}
}

// CampaignTags handles PUT /api/campaigns/{id}/tags. A campaign cannot be
// edited once created, so its tags are replaced through this call.
func (as *Server) CampaignTags(w http.ResponseWriter, r *http.Request) {
	if r.Method != "PUT" {
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}
	id, _ := strconv.ParseInt(mux.Vars(r)["id"], 0, 64)
	payload := struct {
		Tags []string `json:"tags"`
	}{}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "Invalid JSON structure"}, http.StatusBadRequest)
		return
	}
	tags, err := models.SetCampaignTags(id, campaignScope(r), payload.Tags)
	if err != nil {
		msg := err.Error()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			msg = "Campaign not found"
		}
		JSONResponse(w, models.Response{Success: false, Message: msg}, tagErrorStatus(err))
		return
	}
	JSONResponse(w, map[string][]string{"tags": tags}, http.StatusOK)
}

// filterByTag narrows a list to the objects that carry at least one of the
// tags named in the request's ?tag= parameters (repeatable). Without the
// parameter the list is returned unchanged.
func filterByTag[T any](r *http.Request, taggableType string, items []T, id func(T) int64) []T {
	names := r.URL.Query()["tag"]
	if len(names) == 0 {
		return items
	}
	allowed, err := models.TaggedIDs(taggableType, ctx.Get(r, "organization_id").(int64), names)
	if err != nil {
		log.Error(err)
	}
	out := make([]T, 0, len(items))
	for _, item := range items {
		if allowed[id(item)] {
			out = append(out, item)
		}
	}
	return out
}
