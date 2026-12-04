package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/hookline/hookline/internal/models"
)

// The Phish Scale rating of a campaign: read by everyone in the
// organization, written by those who may change objects, and absent for
// everyone else. It shows up in the trend and in the exports.
func TestPhishScaleAPI(t *testing.T) {
	testCtx := setupTest(t)
	createTestData(t)
	own := testCtx.admin.OrganizationId
	other := createOrg(t, "Other Org")
	foreign := createUserInOrg(t, "foreign-admin", models.RoleAdmin, other.Id)
	auditor := createUserInOrg(t, "auditor", models.RoleAuditor, own)
	const url = "/api/campaigns/1/phishscale"
	input := models.PhishScaleInput{PremiseAlignment: "medium", Notes: "payroll week",
		Cues: map[string]int{"urgency": 2, "generic_greeting": 1}}

	w := call(t, testCtx, http.MethodGet, url, auditor.ApiKey, nil)
	expectStatus(t, w, http.StatusOK)
	blank := models.PhishScaleResult{}
	decodeInto(t, w.Body.Bytes(), &blank)
	if blank.Assessed || len(blank.Catalog) != 23 {
		t.Fatalf("unexpected blank rating: %+v", blank)
	}

	expectStatus(t, call(t, testCtx, http.MethodPut, url, auditor.ApiKey, input), http.StatusForbidden)
	expectStatus(t, call(t, testCtx, http.MethodPut, url, foreign.ApiKey, input), http.StatusNotFound)
	expectStatus(t, call(t, testCtx, http.MethodGet, url, foreign.ApiKey, nil), http.StatusNotFound)
	expectStatus(t, call(t, testCtx, http.MethodPut, url, testCtx.apiKey,
		models.PhishScaleInput{PremiseAlignment: "extreme"}), http.StatusBadRequest)
	expectStatus(t, call(t, testCtx, http.MethodPut, url, testCtx.apiKey,
		models.PhishScaleInput{Cues: map[string]int{"made_up": 1}}), http.StatusBadRequest)
	expectStatus(t, call(t, testCtx, http.MethodPost, url, testCtx.apiKey, input), http.StatusMethodNotAllowed)
	if got, _ := models.GetPhishScale(1, own); got.Assessed {
		t.Fatalf("a refused request stored a rating: %+v", got)
	}

	w = call(t, testCtx, http.MethodPut, url, testCtx.apiKey, input)
	expectStatus(t, w, http.StatusOK)
	saved := models.PhishScaleResult{}
	decodeInto(t, w.Body.Bytes(), &saved)
	if !saved.Assessed || saved.CueCount != 3 || saved.Difficulty != models.DifficultyVeryDifficult {
		t.Fatalf("unexpected rating: %+v", saved)
	}
	expectStatus(t, call(t, testCtx, http.MethodGet, url, foreign.ApiKey, nil), http.StatusNotFound)

	// The trend: ours has the campaign with its rating, theirs is empty.
	trend := []models.PhishScaleTrendEntry{}
	w = call(t, testCtx, http.MethodGet, "/api/reports/phish-scale", auditor.ApiKey, nil)
	expectStatus(t, w, http.StatusOK)
	decodeInto(t, w.Body.Bytes(), &trend)
	if len(trend) != 1 || trend[0].CampaignId != 1 || trend[0].DifficultyLabel != "Very difficult" {
		t.Fatalf("unexpected trend: %+v", trend)
	}
	w = call(t, testCtx, http.MethodGet, "/api/reports/phish-scale", foreign.ApiKey, nil)
	expectStatus(t, w, http.StatusOK)
	if strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatalf("foreign organization sees a trend: %s", w.Body.String())
	}

	// Both exports still render, now with the rating.
	for _, export := range []string{"/api/campaigns/1/export.pdf", "/api/campaigns/1/export.xlsx"} {
		w = call(t, testCtx, http.MethodGet, export, auditor.ApiKey, nil)
		expectStatus(t, w, http.StatusOK)
		if w.Body.Len() == 0 {
			t.Fatalf("%s is empty", export)
		}
		expectStatus(t, call(t, testCtx, http.MethodGet, export, foreign.ApiKey, nil), http.StatusNotFound)
	}

	// Deleting the campaign removes the rating with it.
	expectStatus(t, call(t, testCtx, http.MethodDelete, "/api/campaigns/1", testCtx.apiKey, nil), http.StatusOK)
	expectStatus(t, call(t, testCtx, http.MethodGet, url, testCtx.apiKey, nil), http.StatusNotFound)
}
