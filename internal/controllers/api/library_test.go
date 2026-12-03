package api

import (
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hookline/hookline/internal/library"
	"github.com/hookline/hookline/internal/models"
)

func doLibraryRequest(testCtx *testContext, method, path string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, nil)
	r.Header.Set("Authorization", "Bearer "+testCtx.apiKey)
	w := httptest.NewRecorder()
	testCtx.apiServer.ServeHTTP(w, r)
	return w
}

func TestLibraryList(t *testing.T) {
	testCtx := setupTest(t)

	w := doLibraryRequest(testCtx, http.MethodGet, "/api/library/")
	if w.Code != http.StatusOK {
		t.Fatalf("unexpected status code. expected %d got %d: %s", http.StatusOK, w.Code, w.Body.String())
	}
	var got []library.Template
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("error decoding response: %v", err)
	}
	if len(got) != len(library.All()) {
		t.Fatalf("expected %d entries, got %d", len(library.All()), len(got))
	}
}

func TestLibraryEntryNotFound(t *testing.T) {
	testCtx := setupTest(t)

	w := doLibraryRequest(testCtx, http.MethodGet, "/api/library/does-not-exist")
	if w.Code != http.StatusNotFound {
		t.Fatalf("unexpected status code. expected %d got %d", http.StatusNotFound, w.Code)
	}
}

func TestLibraryImportWithLandingPageAndFollowUp(t *testing.T) {
	testCtx := setupTest(t)

	// payroll_de has a landing page and a follow-up email.
	w := doLibraryRequest(testCtx, http.MethodPost, "/api/library/payroll_de/import")
	if w.Code != http.StatusCreated {
		t.Fatalf("unexpected status code. expected %d got %d: %s", http.StatusCreated, w.Code, w.Body.String())
	}
	var resp libraryImportResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("error decoding response: %v", err)
	}
	if !resp.Success {
		t.Fatalf("expected success, got %+v", resp)
	}
	if resp.TemplateID == 0 || resp.PageID == 0 || resp.FollowUpID == 0 {
		t.Fatalf("expected template, page, and follow-up to all be created, got %+v", resp)
	}

	tpl, err := models.GetTemplate(resp.TemplateID, 1)
	if err != nil {
		t.Fatalf("error fetching imported template: %v", err)
	}
	wantTpl, _ := library.Get("payroll_de")
	if tpl.Subject != wantTpl.Subject || tpl.HTML != wantTpl.EmailHTML {
		t.Fatal("imported template content doesn't match the library entry")
	}

	page, err := models.GetPage(resp.PageID, 1)
	if err != nil {
		t.Fatalf("error fetching imported page: %v", err)
	}
	if !page.CaptureCredentials || !page.CapturePasswords {
		t.Fatalf("expected imported page to capture credentials and passwords, got %+v", page)
	}
	if !page.AwarenessEnabled {
		t.Fatal("expected imported page to have the awareness module enabled by default")
	}
	if !strings.Contains(page.AwarenessHTML, html.EscapeString(wantTpl.AwarenessTitle)) {
		t.Fatalf("expected imported page's AwarenessHTML to contain the library entry's AwarenessTitle, got: %s", page.AwarenessHTML)
	}
	for _, flag := range wantTpl.AwarenessRedFlags {
		if !strings.Contains(page.AwarenessHTML, html.EscapeString(flag)) {
			t.Fatalf("expected imported page's AwarenessHTML to contain red flag %q", flag)
		}
	}

	followUp, err := models.GetTemplate(resp.FollowUpID, 1)
	if err != nil {
		t.Fatalf("error fetching imported follow-up template: %v", err)
	}
	if followUp.HTML != wantTpl.FollowUpEmailHTML {
		t.Fatal("imported follow-up template content doesn't match the library entry")
	}
}

func TestLibraryImportWithoutLandingPage(t *testing.T) {
	testCtx := setupTest(t)

	// ceo_fraud has no landing page.
	w := doLibraryRequest(testCtx, http.MethodPost, "/api/library/ceo_fraud/import")
	if w.Code != http.StatusCreated {
		t.Fatalf("unexpected status code. expected %d got %d: %s", http.StatusCreated, w.Code, w.Body.String())
	}
	var resp libraryImportResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("error decoding response: %v", err)
	}
	if resp.TemplateID == 0 {
		t.Fatalf("expected a template to be created, got %+v", resp)
	}
	if resp.PageID != 0 {
		t.Fatalf("expected no page to be created for a template with HasLandingPage=false, got %+v", resp)
	}
}

func TestLibraryImportEmailOnly(t *testing.T) {
	testCtx := setupTest(t)

	// payroll_de has a landing page and a follow-up email.
	w := doLibraryRequest(testCtx, http.MethodPost, "/api/library/payroll_de/import?part=email")
	if w.Code != http.StatusCreated {
		t.Fatalf("unexpected status code. expected %d got %d: %s", http.StatusCreated, w.Code, w.Body.String())
	}
	var resp libraryImportResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("error decoding response: %v", err)
	}
	if resp.TemplateID == 0 || resp.FollowUpID == 0 {
		t.Fatalf("expected the email and its follow-up to be created, got %+v", resp)
	}
	if resp.PageID != 0 {
		t.Fatalf("expected no page for part=email, got %+v", resp)
	}
	pages, err := models.GetPages(1)
	if err != nil {
		t.Fatalf("error listing pages: %v", err)
	}
	if len(pages) != 0 {
		t.Fatalf("expected no pages to exist, found %d", len(pages))
	}
}

func TestLibraryImportPageOnly(t *testing.T) {
	testCtx := setupTest(t)

	w := doLibraryRequest(testCtx, http.MethodPost, "/api/library/payroll_de/import?part=page")
	if w.Code != http.StatusCreated {
		t.Fatalf("unexpected status code. expected %d got %d: %s", http.StatusCreated, w.Code, w.Body.String())
	}
	var resp libraryImportResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("error decoding response: %v", err)
	}
	if resp.PageID == 0 {
		t.Fatalf("expected a page to be created, got %+v", resp)
	}
	if resp.TemplateID != 0 || resp.FollowUpID != 0 {
		t.Fatalf("expected no templates for part=page, got %+v", resp)
	}
	templates, err := models.GetTemplates(1)
	if err != nil {
		t.Fatalf("error listing templates: %v", err)
	}
	if len(templates) != 0 {
		t.Fatalf("expected no templates to exist, found %d", len(templates))
	}
}

func TestLibraryImportPageOnlyWithoutLandingPage(t *testing.T) {
	testCtx := setupTest(t)

	// ceo_fraud has no landing page, so there is nothing to import.
	w := doLibraryRequest(testCtx, http.MethodPost, "/api/library/ceo_fraud/import?part=page")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("unexpected status code. expected %d got %d: %s", http.StatusBadRequest, w.Code, w.Body.String())
	}
}

func TestLibraryImportUnknownPart(t *testing.T) {
	testCtx := setupTest(t)

	w := doLibraryRequest(testCtx, http.MethodPost, "/api/library/payroll_de/import?part=everything")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("unexpected status code. expected %d got %d: %s", http.StatusBadRequest, w.Code, w.Body.String())
	}
}

func TestLibraryListIncludesAwarenessPage(t *testing.T) {
	testCtx := setupTest(t)

	w := doLibraryRequest(testCtx, http.MethodGet, "/api/library/")
	var entries []libraryEntryResponse
	if err := json.Unmarshal(w.Body.Bytes(), &entries); err != nil {
		t.Fatalf("error decoding response: %v", err)
	}
	for _, e := range entries {
		if e.HasLandingPage != (e.AwarenessPageHTML != "") {
			t.Fatalf("%s: has_landing_page=%v but awareness page present=%v", e.Key, e.HasLandingPage, e.AwarenessPageHTML != "")
		}
	}
}

func TestLibraryImportTwiceGetsUniqueNames(t *testing.T) {
	testCtx := setupTest(t)

	w1 := doLibraryRequest(testCtx, http.MethodPost, "/api/library/parcel_notification/import")
	w2 := doLibraryRequest(testCtx, http.MethodPost, "/api/library/parcel_notification/import")
	if w1.Code != http.StatusCreated || w2.Code != http.StatusCreated {
		t.Fatalf("expected both imports to succeed, got %d and %d", w1.Code, w2.Code)
	}
	var r1, r2 libraryImportResponse
	json.Unmarshal(w1.Body.Bytes(), &r1)
	json.Unmarshal(w2.Body.Bytes(), &r2)
	if r1.TemplateName == r2.TemplateName {
		t.Fatalf("expected the second import to get a distinct name, both were %q", r1.TemplateName)
	}
	if r2.TemplateName != fmt.Sprintf("%s (2)", r1.TemplateName) {
		t.Fatalf("expected second import name to be %q (2), got %q", r1.TemplateName, r2.TemplateName)
	}
}

func TestLibraryImportUnknownKey(t *testing.T) {
	testCtx := setupTest(t)

	w := doLibraryRequest(testCtx, http.MethodPost, "/api/library/does-not-exist/import")
	if w.Code != http.StatusNotFound {
		t.Fatalf("unexpected status code. expected %d got %d", http.StatusNotFound, w.Code)
	}
}

func TestLibraryRequiresAPIKey(t *testing.T) {
	testCtx := setupTest(t)
	_ = testCtx

	r := httptest.NewRequest(http.MethodGet, "/api/library/", nil)
	w := httptest.NewRecorder()
	testCtx.apiServer.ServeHTTP(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("unexpected status code. expected %d got %d", http.StatusUnauthorized, w.Code)
	}
}
