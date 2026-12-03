package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/hookline/hookline/internal/audit"
	"github.com/hookline/hookline/internal/safe"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	ctx "github.com/hookline/hookline/internal/context"
	log "github.com/hookline/hookline/internal/logger"
	"github.com/hookline/hookline/internal/models"
	"github.com/hookline/hookline/internal/report"
	"gorm.io/gorm"
)

// campaignScope returns the organization whose campaigns the request may
// see: the organization the caller works in. A campaign that belongs to a
// different organization is simply not found.
func campaignScope(r *http.Request) int64 {
	return ctx.Get(r, "organization_id").(int64)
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
// Campaigns belong to an organization: the listing holds every campaign of
// the organization the caller works in (see mid.OrganizationHeader).
func (as *Server) Campaigns(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		cs, err := models.GetCampaigns(campaignScope(r))
		if err != nil {
			log.Error(err)
		}
		for i := range cs {
			cs[i] = withoutSMTPSecret(cs[i])
		}
		cs = filterByTag(r, models.TaggableCampaign, cs, func(c models.Campaign) int64 { return c.Id })
		JSONResponse(w, cs, http.StatusOK)
	//POST: Create a new campaign and return it as JSON
	case "POST":
		c := models.Campaign{}
		// Put the request into a campaign
		err := json.NewDecoder(r.Body).Decode(&c)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "Invalid JSON structure"}, http.StatusBadRequest)
			return
		}
		c.OrganizationId = campaignScope(r)
		err = models.PostCampaign(&c, ctx.Get(r, "user_id").(int64))
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusBadRequest)
			return
		}
		// If the campaign is scheduled to launch immediately, send it to the worker.
		// Otherwise, the worker will pick it up at the scheduled time
		record(r, audit.EventCampaignCreated, campaignTarget(c.Id, c.Name), map[string]any{
			"recipients": len(c.Results), "launch_date": c.LaunchDate})
		if c.Status == models.CampaignInProgress {
			record(r, audit.EventCampaignLaunched, campaignTarget(c.Id, c.Name), nil)
			safe.Go("campaign launch", func() { as.worker.LaunchCampaign(c) })
		}
		JSONResponse(w, withoutSMTPSecret(c), http.StatusCreated)
	}
}

// CampaignsSummary returns the summary of every campaign of the
// organization the caller works in.
func (as *Server) CampaignsSummary(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		cs, err := models.GetCampaignSummaries(campaignScope(r))
		if err != nil {
			log.Error(err)
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
			return
		}
		cs.Campaigns = filterByTag(r, models.TaggableCampaign, cs.Campaigns, func(c models.CampaignSummary) int64 { return c.Id })
		cs.Total = int64(len(cs.Campaigns))
		JSONResponse(w, cs, http.StatusOK)
	}
}

// Campaign returns details about the requested campaign. If the campaign is not
// valid, APICampaign returns null.
func (as *Server) Campaign(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.ParseInt(vars["id"], 0, 64)
	c, err := models.GetCampaign(id, campaignScope(r))
	if err != nil {
		log.Error(err)
		JSONResponse(w, models.Response{Success: false, Message: "Campaign not found"}, http.StatusNotFound)
		return
	}
	switch r.Method {
	case "GET":
		JSONResponse(w, withoutSMTPSecret(c), http.StatusOK)
	case "DELETE":
		err = models.DeleteCampaign(id)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "Error deleting campaign"}, http.StatusInternalServerError)
			return
		}
		record(r, audit.EventCampaignDeleted, campaignTarget(c.Id, c.Name), nil)
		JSONResponse(w, models.Response{Success: true, Message: "Campaign deleted successfully!"}, http.StatusOK)
	}
}

// CampaignResults returns just the results for a given campaign to
// significantly reduce the information returned.
func (as *Server) CampaignResults(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.ParseInt(vars["id"], 0, 64)
	cr, err := models.GetCampaignResults(id, campaignScope(r))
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
	switch r.Method {
	case "GET":
		cs, err := models.GetCampaignSummary(id, campaignScope(r))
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
	switch r.Method {
	// GET is what GoPhish clients use; the dashboard sends a POST.
	case "GET", "POST":
		before, err := models.GetCampaignSummary(id, campaignScope(r))
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "Campaign not found"}, http.StatusNotFound)
			return
		}
		err = models.CompleteCampaign(id, campaignScope(r))
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "Error completing campaign"}, http.StatusInternalServerError)
			return
		}
		record(r, audit.EventCampaignCompleted, campaignTarget(id, before.Name), nil)
		if before.ScrubOnComplete && before.ScrubbedDate == nil {
			record(r, audit.EventCampaignScrubbed, campaignTarget(id, before.Name), map[string]any{"on_complete": true})
		}
		JSONResponse(w, models.Response{Success: true, Message: "Campaign completed successfully!"}, http.StatusOK)
	}
}

// CampaignScrub (/api/campaigns/{id}/scrub) permanently removes the
// personal data of a completed campaign; see models.ScrubCampaign. Only
// the figures stay, and it cannot be undone.
func (as *Server) CampaignScrub(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}
	vars := mux.Vars(r)
	id, _ := strconv.ParseInt(vars["id"], 0, 64)
	before, err := models.GetCampaignSummary(id, campaignScope(r))
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "Campaign not found"}, http.StatusNotFound)
		return
	}
	err = models.ScrubCampaign(id, campaignScope(r))
	if errors.Is(err, models.ErrCampaignNotComplete) {
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusConflict)
		return
	}
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "Error anonymizing campaign"}, http.StatusInternalServerError)
		return
	}
	if before.ScrubbedDate == nil {
		record(r, audit.EventCampaignScrubbed, campaignTarget(id, before.Name), nil)
	}
	JSONResponse(w, models.Response{Success: true, Message: "Campaign anonymized"}, http.StatusOK)
}

// CampaignPositionStats returns the campaign's funnel stats broken down by
// recipient Position, for the department/group reporting view.
func (as *Server) CampaignPositionStats(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.ParseInt(vars["id"], 0, 64)
	switch r.Method {
	case "GET":
		ps, err := models.GetCampaignStatsByPosition(id, campaignScope(r))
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
func (as *Server) campaignReportData(w http.ResponseWriter, r *http.Request, id int64) (models.CampaignSummary, models.CampaignResults, []models.PositionStats, report.PhishScale, bool) {
	scale := report.PhishScale{}
	oid := campaignScope(r)
	summary, err := models.GetCampaignSummary(id, oid)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			JSONResponse(w, models.Response{Success: false, Message: "Campaign not found"}, http.StatusNotFound)
		} else {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
		}
		log.Error(err)
		return summary, models.CampaignResults{}, nil, scale, false
	}
	results, err := models.GetCampaignResults(id, oid)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "Campaign not found"}, http.StatusNotFound)
		log.Error(err)
		return summary, results, nil, scale, false
	}
	positions, err := models.GetCampaignStatsByPosition(id, oid)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
		log.Error(err)
		return summary, results, nil, scale, false
	}
	// The rating and the trend are an addition to the report: without
	// them it is still worth having, so a failure here is only logged.
	if rating, err := models.GetPhishScale(id, oid); err == nil {
		scale.Rating = rating
	} else {
		log.Error(err)
	}
	if trend, err := models.GetPhishScaleTrend(oid); err == nil {
		scale.Trend = trend
	} else {
		log.Error(err)
	}
	return summary, results, positions, scale, true
}

// CampaignExportPDF returns a PDF report of the campaign's results and
// funnel statistics, as a file download.
func (as *Server) CampaignExportPDF(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.ParseInt(vars["id"], 0, 64)
	if r.Method != "GET" {
		return
	}
	summary, results, positions, scale, ok := as.campaignReportData(w, r, id)
	if !ok {
		return
	}
	data, err := report.CampaignPDF(summary, results, positions, scale)
	if err != nil {
		log.Error(err)
		JSONResponse(w, models.Response{Success: false, Message: "Error generating PDF report"}, http.StatusInternalServerError)
		return
	}
	record(r, audit.EventCampaignExported, campaignTarget(id, summary.Name), map[string]any{"format": "pdf"})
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
	summary, results, positions, scale, ok := as.campaignReportData(w, r, id)
	if !ok {
		return
	}
	data, err := report.CampaignExcel(summary, results, positions, scale)
	if err != nil {
		log.Error(err)
		JSONResponse(w, models.Response{Success: false, Message: "Error generating Excel report"}, http.StatusInternalServerError)
		return
	}
	record(r, audit.EventCampaignExported, campaignTarget(id, summary.Name), map[string]any{"format": "xlsx"})
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="campaign-%d-report.xlsx"`, id))
	w.Write(data)
}

// RecipientHistory returns a single recipient's results across every
// campaign the current user has run, given an ?email= query parameter.
// This powers the per-recipient drill-down in the reporting UI.
func (as *Server) RecipientHistory(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		email := r.URL.Query().Get("email")
		if email == "" {
			JSONResponse(w, models.Response{Success: false, Message: "email is required"}, http.StatusBadRequest)
			return
		}
		history, err := models.GetRecipientHistory(email, campaignScope(r))
		if err != nil {
			log.Error(err)
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
			return
		}
		JSONResponse(w, history, http.StatusOK)
	}
}

// Analytics returns the awareness picture of the organization the caller
// works in across all its campaigns: outcome totals, the breakdown by
// position, and each recipient's record with a suggested follow-up.
func (as *Server) Analytics(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}
	a, err := models.GetOrganizationAnalytics(campaignScope(r))
	if err != nil {
		log.Error(err)
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
		return
	}
	JSONResponse(w, a, http.StatusOK)
}
