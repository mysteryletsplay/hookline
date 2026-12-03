package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hookline/hookline/internal/models"
)

func doAuthedRequest(testCtx *testContext, method, path string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, nil)
	r.Header.Set("Authorization", "Bearer "+testCtx.apiKey)
	w := httptest.NewRecorder()
	testCtx.apiServer.ServeHTTP(w, r)
	return w
}

func TestCampaignPositionStats(t *testing.T) {
	testCtx := setupTest(t)
	createTestData(t)

	w := doAuthedRequest(testCtx, http.MethodGet, "/api/campaigns/1/positions")
	if w.Code != http.StatusOK {
		t.Fatalf("unexpected status code. expected %d got %d: %s", http.StatusOK, w.Code, w.Body.String())
	}
	var got []models.PositionStats
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("error decoding response: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected a single (unspecified) position bucket, got %+v", got)
	}
	if got[0].Stats.Total != 2 {
		t.Fatalf("expected 2 recipients, got %d", got[0].Stats.Total)
	}
}

func TestCampaignPositionStatsNotFound(t *testing.T) {
	testCtx := setupTest(t)
	createTestData(t)

	w := doAuthedRequest(testCtx, http.MethodGet, "/api/campaigns/999/positions")
	if w.Code != http.StatusNotFound {
		t.Fatalf("unexpected status code. expected %d got %d", http.StatusNotFound, w.Code)
	}
}

func TestCampaignExportPDF(t *testing.T) {
	testCtx := setupTest(t)
	createTestData(t)

	w := doAuthedRequest(testCtx, http.MethodGet, "/api/campaigns/1/export.pdf")
	if w.Code != http.StatusOK {
		t.Fatalf("unexpected status code. expected %d got %d: %s", http.StatusOK, w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/pdf" {
		t.Fatalf("unexpected Content-Type: %s", ct)
	}
	body := w.Body.Bytes()
	if len(body) < 5 || string(body[:5]) != "%PDF-" {
		t.Fatalf("response does not look like a PDF file")
	}
}

func TestCampaignExportExcel(t *testing.T) {
	testCtx := setupTest(t)
	createTestData(t)

	w := doAuthedRequest(testCtx, http.MethodGet, "/api/campaigns/1/export.xlsx")
	if w.Code != http.StatusOK {
		t.Fatalf("unexpected status code. expected %d got %d: %s", http.StatusOK, w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" {
		t.Fatalf("unexpected Content-Type: %s", ct)
	}
	body := w.Body.Bytes()
	// .xlsx is a zip archive, which starts with the "PK" local file header signature.
	if len(body) < 2 || body[0] != 'P' || body[1] != 'K' {
		t.Fatalf("response does not look like an xlsx file")
	}
}

func TestRecipientHistory(t *testing.T) {
	testCtx := setupTest(t)
	createTestData(t)

	w := doAuthedRequest(testCtx, http.MethodGet, "/api/reports/recipient-history?email=test1@example.com")
	if w.Code != http.StatusOK {
		t.Fatalf("unexpected status code. expected %d got %d: %s", http.StatusOK, w.Code, w.Body.String())
	}
	var got []models.RecipientHistoryEntry
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("error decoding response: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 history entry, got %d", len(got))
	}
	if got[0].CampaignName != "Test campaign" {
		t.Fatalf("unexpected campaign name: %s", got[0].CampaignName)
	}

	w = doAuthedRequest(testCtx, http.MethodGet, "/api/reports/recipient-history?email=nobody@example.com")
	if w.Code != http.StatusOK {
		t.Fatalf("unexpected status code for unknown recipient. expected %d got %d", http.StatusOK, w.Code)
	}
	var none []models.RecipientHistoryEntry
	if err := json.Unmarshal(w.Body.Bytes(), &none); err != nil {
		t.Fatalf("error decoding response: %v", err)
	}
	if len(none) != 0 {
		t.Fatalf("expected no history for unknown recipient, got %+v", none)
	}
}

func TestRecipientHistoryRequiresEmail(t *testing.T) {
	testCtx := setupTest(t)
	createTestData(t)

	w := doAuthedRequest(testCtx, http.MethodGet, "/api/reports/recipient-history")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("unexpected status code. expected %d got %d", http.StatusBadRequest, w.Code)
	}
}
