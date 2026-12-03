package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	ctx "github.com/hookline/hookline/internal/context"
	log "github.com/hookline/hookline/internal/logger"
	"github.com/hookline/hookline/internal/models"
	"github.com/hookline/hookline/internal/report"
	"github.com/jinzhu/gorm"
)

// campaignScope returns the user id a single campaign has to be loaded as.
//
// Campaigns are stored per user. A plain user can only reach their own. An
// Org Admin or Super Admin can also reach the campaigns of the other
// members of their organization, matching what the campaign list and the
// summary dashboard show them. For those the owner's id is returned;
// everything else resolves to the caller's own id, so a campaign outside the
// caller's organization is simply not found.
func campaignScope(r *http.Request, id int64) int64 {
	currentUser := ctx.Get(r, "user").(models.User)
	hasSystem, err := currentUser.HasPermission(models.PermissionModifySystem)
	if err != nil || !hasSystem {
		return currentUser.Id
	}
	owner, err := models.GetCampaignOwner(id)
	if err != nil || owner.OrganizationId != currentUser.OrganizationId {
		return currentUser.Id
	}
	return owner.Id
}

// withoutSMTPSecret blanks the sending profile's password in a campaign
// that is about to be serialised. Nothing that reads a campaign needs it
// (profiles are edited through /api/smtp/), and the campaign list of an
// administrator includes other users' campaigns.
func withoutSMTPSecret(c models.Campaign) models.Campaign {
	c.SMTP.Password = ""
	return c
}

// Campaigns returns a list of campaigns if requested via GET.
// If requested via POST, APICampaigns creates a new campaign and returns a reference to it.
//
// The scope of the GET listing depends on the caller's role: a plain user
// sees only their own campaigns (unchanged from upstream GoPhish); an Org
// Admin or Super Admin sees every campaign belonging to any user within
// their organization (Super Admin: their own organization — use the
// Organizations API to inspect others').
func (as *Server) Campaigns(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == "GET":
		currentUser := ctx.Get(r, "user").(models.User)
		hasSystem, err := currentUser.HasPermission(models.PermissionModifySystem)
		if err != nil {
			log.Error(err)
		}
		var cs []models.Campaign
		if hasSystem {
			cs, err = models.GetCampaignsByOrganization(currentUser.OrganizationId)
		} else {
			cs, err = models.GetCampaigns(currentUser.Id)
		}
		if err != nil {
			log.Error(err)
		}
		for i := range cs {
			cs[i] = withoutSMTPSecret(cs[i])
		}
		JSONResponse(w, cs, http.StatusOK)
	//POST: Create a new campaign and return it as JSON
	case r.Method == "POST":
		c := models.Campaign{}
		// Put the request into a campaign
		err := json.NewDecoder(r.Body).Decode(&c)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "Invalid JSON structure"}, http.StatusBadRequest)
			return
		}
		err = models.PostCampaign(&c, ctx.Get(r, "user_id").(int64))
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusBadRequest)
			return
		}
		// If the campaign is scheduled to launch immediately, send it to the worker.
		// Otherwise, the worker will pick it up at the scheduled time
		if c.Status == models.CampaignInProgress {
			go as.worker.LaunchCampaign(c)
		}
		JSONResponse(w, withoutSMTPSecret(c), http.StatusCreated)
	}
}

// CampaignsSummary returns the summary for the current user's campaigns.
// Like Campaigns, an Org Admin or Super Admin instead sees the summary
// across every campaign in their organization, so the reporting dashboard
// matches the scope of the campaign list.
func (as *Server) CampaignsSummary(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == "GET":
		currentUser := ctx.Get(r, "user").(models.User)
		hasSystem, err := currentUser.HasPermission(models.PermissionModifySystem)
		if err != nil {
			log.Error(err)
		}
		var cs models.CampaignSummaries
		if hasSystem {
			cs, err = models.GetCampaignSummariesByOrganization(currentUser.OrganizationId)
		} else {
			cs, err = models.GetCampaignSummaries(currentUser.Id)
		}
		if err != nil {
			log.Error(err)
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
			return
		}
		JSONResponse(w, cs, http.StatusOK)
	}
}

// Campaign returns details about the requested campaign. If the campaign is not
// valid, APICampaign returns null.
func (as *Server) Campaign(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.ParseInt(vars["id"], 0, 64)
	c, err := models.GetCampaign(id, campaignScope(r, id))
	if err != nil {
		log.Error(err)
		JSONResponse(w, models.Response{Success: false, Message: "Campaign not found"}, http.StatusNotFound)
		return
	}
	switch {
	case r.Method == "GET":
		JSONResponse(w, withoutSMTPSecret(c), http.StatusOK)
	case r.Method == "DELETE":
		err = models.DeleteCampaign(id)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "Error deleting campaign"}, http.StatusInternalServerError)
			return
		}
		JSONResponse(w, models.Response{Success: true, Message: "Campaign deleted successfully!"}, http.StatusOK)
	}
}

// CampaignResults returns just the results for a given campaign to
// significantly reduce the information returned.
func (as *Server) CampaignResults(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.ParseInt(vars["id"], 0, 64)
	cr, err := models.GetCampaignResults(id, campaignScope(r, id))
	if err != nil {
		log.Error(err)
		JSONResponse(w, models.Response{Success: false, Message: "Campaign not found"}, http.StatusNotFound)
		return
	}
	if r.Method == "GET" {
		JSONResponse(w, cr, http.StatusOK)
		return
	}
}

// CampaignSummary returns the summary for a given campaign.
func (as *Server) CampaignSummary(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.ParseInt(vars["id"], 0, 64)
	switch {
	case r.Method == "GET":
		cs, err := models.GetCampaignSummary(id, campaignScope(r, id))
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				JSONResponse(w, models.Response{Success: false, Message: "Campaign not found"}, http.StatusNotFound)
			} else {
				JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
			}
			log.Error(err)
			return
		}
		JSONResponse(w, cs, http.StatusOK)
	}
}

// CampaignComplete effectively "ends" a campaign.
// Future phishing emails clicked will return a simple "404" page.
func (as *Server) CampaignComplete(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.ParseInt(vars["id"], 0, 64)
	switch {
	case r.Method == "GET":
		err := models.CompleteCampaign(id, campaignScope(r, id))
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "Error completing campaign"}, http.StatusInternalServerError)
			return
		}
		JSONResponse(w, models.Response{Success: true, Message: "Campaign completed successfully!"}, http.StatusOK)
	}
}

// CampaignPositionStats returns the campaign's funnel stats broken down by
// recipient Position, for the department/group reporting view.
func (as *Server) CampaignPositionStats(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.ParseInt(vars["id"], 0, 64)
	switch {
	case r.Method == "GET":
		ps, err := models.GetCampaignStatsByPosition(id, campaignScope(r, id))
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				JSONResponse(w, models.Response{Success: false, Message: "Campaign not found"}, http.StatusNotFound)
			} else {
				JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
			}
			log.Error(err)
			return
		}
		JSONResponse(w, ps, http.StatusOK)
	}
}

// campaignReportData fetches everything CampaignExportPDF/CampaignExportExcel
// need, scoped to the requesting user, or responds with an error and
// returns ok=false if the campaign isn't found or can't be read.
func (as *Server) campaignReportData(w http.ResponseWriter, r *http.Request, id int64) (models.CampaignSummary, models.CampaignResults, []models.PositionStats, bool) {
	uid := campaignScope(r, id)
	summary, err := models.GetCampaignSummary(id, uid)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			JSONResponse(w, models.Response{Success: false, Message: "Campaign not found"}, http.StatusNotFound)
		} else {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
		}
		log.Error(err)
		return summary, models.CampaignResults{}, nil, false
	}
	results, err := models.GetCampaignResults(id, uid)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "Campaign not found"}, http.StatusNotFound)
		log.Error(err)
		return summary, results, nil, false
	}
	positions, err := models.GetCampaignStatsByPosition(id, uid)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
		log.Error(err)
		return summary, results, nil, false
	}
	return summary, results, positions, true
}

// CampaignExportPDF returns a PDF report of the campaign's results and
// funnel statistics, as a file download.
func (as *Server) CampaignExportPDF(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.ParseInt(vars["id"], 0, 64)
	if r.Method != "GET" {
		return
	}
	summary, results, positions, ok := as.campaignReportData(w, r, id)
	if !ok {
		return
	}
	data, err := report.CampaignPDF(summary, results, positions)
	if err != nil {
		log.Error(err)
		JSONResponse(w, models.Response{Success: false, Message: "Error generating PDF report"}, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="campaign-%d-report.pdf"`, id))
	w.Write(data)
}

// CampaignExportExcel returns an Excel (.xlsx) report of the campaign's
// results and funnel statistics, as a file download.
func (as *Server) CampaignExportExcel(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.ParseInt(vars["id"], 0, 64)
	if r.Method != "GET" {
		return
	}
	summary, results, positions, ok := as.campaignReportData(w, r, id)
	if !ok {
		return
	}
	data, err := report.CampaignExcel(summary, results, positions)
	if err != nil {
		log.Error(err)
		JSONResponse(w, models.Response{Success: false, Message: "Error generating Excel report"}, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="campaign-%d-report.xlsx"`, id))
	w.Write(data)
}

// RecipientHistory returns a single recipient's results across every
// campaign the current user has run, given an ?email= query parameter.
// This powers the per-recipient drill-down in the reporting UI.
func (as *Server) RecipientHistory(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == "GET":
		email := r.URL.Query().Get("email")
		if email == "" {
			JSONResponse(w, models.Response{Success: false, Message: "email is required"}, http.StatusBadRequest)
			return
		}
		history, err := models.GetRecipientHistory(email, ctx.Get(r, "user_id").(int64))
		if err != nil {
			log.Error(err)
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
			return
		}
		JSONResponse(w, history, http.StatusOK)
	}
}
