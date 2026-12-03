package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	log "github.com/hookline/hookline/internal/logger"
	"github.com/hookline/hookline/internal/models"
	"gorm.io/gorm"
)

// CampaignPhishScale handles /api/campaigns/{id}/phishscale: GET reads the
// NIST Phish Scale rating of a campaign of the caller's organization (an
// empty one when it has not been rated), PUT saves it. Ported from
// Gophish-NG.
func (as *Server) CampaignPhishScale(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(mux.Vars(r)["id"], 0, 64)
	oid := campaignScope(r)
	switch r.Method {
	case "GET":
		result, err := models.GetPhishScale(id, oid)
		if err != nil {
			phishScaleError(w, err)
			return
		}
		JSONResponse(w, result, http.StatusOK)
	case "PUT":
		input := models.PhishScaleInput{}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "Invalid JSON structure"}, http.StatusBadRequest)
			return
		}
		result, err := models.SavePhishScale(id, oid, input)
		if err != nil {
			phishScaleError(w, err)
			return
		}
		JSONResponse(w, result, http.StatusOK)
	default:
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
	}
}

func phishScaleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		JSONResponse(w, models.Response{Success: false, Message: "Campaign not found"}, http.StatusNotFound)
	case errors.Is(err, models.ErrInvalidPremiseAlignment), errors.Is(err, models.ErrNegativeCueCount),
		errors.Is(err, models.ErrCueCountTooHigh), errors.Is(err, models.ErrPhishScaleNotesTooLong),
		strings.HasPrefix(err.Error(), "unknown phish scale cue"):
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusBadRequest)
	default:
		log.Error(err)
		JSONResponse(w, models.Response{Success: false, Message: "Error reading the Phish Scale rating"}, http.StatusInternalServerError)
	}
}

// PhishScaleTrend handles GET /api/reports/phish-scale: every campaign of
// the caller's organization in launch order, with its rating and results.
func (as *Server) PhishScaleTrend(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}
	trend, err := models.GetPhishScaleTrend(campaignScope(r))
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "Error reading the Phish Scale trend"}, http.StatusInternalServerError)
		return
	}
	JSONResponse(w, trend, http.StatusOK)
}
