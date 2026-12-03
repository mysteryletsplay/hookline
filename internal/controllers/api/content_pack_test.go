package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/hookline/hookline/internal/audit"
	"github.com/hookline/hookline/internal/models"
)

// A content pack takes templates and pages out of one organization and
// into another; it never reaches into an organization the caller is not in.
func TestContentPackExportImport(t *testing.T) {
	testCtx := setupTest(t)
	events := captureAudit(t)
	createTestData(t)
	own := testCtx.admin.OrganizationId
	other := createOrg(t, "Other Org")
	foreign := createUserInOrg(t, "foreign-admin", models.RoleAdmin, other.Id)
	foreignAuditor := createUserInOrg(t, "foreign-auditor", models.RoleAuditor, other.Id)
	auditor := createUserInOrg(t, "auditor", models.RoleAuditor, own)

	tpl, _ := models.GetTemplate(1, own)
	tpl.Tags = []string{"finance"}
	tpl.Attachments = []models.Attachment{{Name: "note.txt", Type: "text/plain", Content: "aGVsbG8="}}
	if err := models.PutTemplate(&tpl); err != nil {
		t.Fatal(err)
	}

	// Another organization cannot export our template or page, by id or as "all".
	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/content-packs/export?templates=1", foreign.ApiKey, nil), http.StatusNotFound)
	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/content-packs/export?pages=1", foreign.ApiKey, nil), http.StatusNotFound)
	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/content-packs/export?templates=all&pages=all", foreign.ApiKey, nil), http.StatusBadRequest)
	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/content-packs/export?templates=abc", testCtx.apiKey, nil), http.StatusBadRequest)
	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/content-packs/export?library=nope", testCtx.apiKey, nil), http.StatusNotFound)
	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/content-packs/export?templates=1", testCtx.apiKey, nil), http.StatusMethodNotAllowed)

	// Exporting is reading: the auditor of the organization may.
	w := call(t, testCtx, http.MethodGet, "/api/content-packs/export?templates=1&pages=1&library=payroll_de&name=Starter", auditor.ApiKey, nil)
	expectStatus(t, w, http.StatusOK)
	pack := ContentPack{}
	decodeInto(t, w.Body.Bytes(), &pack)
	if pack.FormatVersion != "1" || pack.Name != "Starter" || len(pack.Templates) != 3 || len(pack.Pages) != 2 {
		t.Fatalf("unexpected pack: version %q, %d templates, %d pages", pack.FormatVersion, len(pack.Templates), len(pack.Pages))
	}
	if pack.Templates[0].Name != "Test Template" || len(pack.Templates[0].Attachments) != 1 || pack.Templates[0].Tags[0] != "finance" {
		t.Fatalf("template lost content on export: %+v", pack.Templates[0])
	}
	if !pack.Pages[1].AwarenessEnabled || pack.Pages[1].AwarenessHTML == "" {
		t.Fatalf("library page was exported without its awareness page")
	}
	for _, leak := range []string{`"id"`, "organization_id", "user_id"} {
		if strings.Contains(w.Body.String(), leak) {
			t.Fatalf("pack contains %s: %s", leak, w.Body.String())
		}
	}

	// Importing is writing: not for an auditor.
	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/content-packs/import", foreignAuditor.ApiKey, pack), http.StatusForbidden)
	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/content-packs/import", foreign.ApiKey, nil), http.StatusMethodNotAllowed)
	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/content-packs/import", foreign.ApiKey,
		map[string]string{"format_version": "2"}), http.StatusBadRequest)

	// Into the other organization: everything arrives under its own name.
	w = call(t, testCtx, http.MethodPost, "/api/content-packs/import", foreign.ApiKey, pack)
	expectStatus(t, w, http.StatusOK)
	result := contentPackImportResult{}
	decodeInto(t, w.Body.Bytes(), &result)
	if len(result.TemplatesImported) != 3 || len(result.PagesImported) != 2 || len(result.Renamed) != 0 || len(result.Errors) != 0 {
		t.Fatalf("unexpected import result: %+v", result)
	}
	imported, err := models.GetTemplateByName("Test Template", other.Id)
	if err != nil {
		t.Fatal(err)
	}
	imported, _ = models.GetTemplate(imported.Id, other.Id)
	if imported.Id == 1 || len(imported.Attachments) != 1 || strings.Join(imported.Tags, ",") != "finance" {
		t.Fatalf("imported template is incomplete: %+v", imported)
	}
	// The tag was created in the importing organization, not shared.
	ownTags, _ := models.GetTags(own)
	otherTags, _ := models.GetTags(other.Id)
	if len(ownTags) != 1 || len(otherTags) != 1 || ownTags[0].Id == otherTags[0].Id {
		t.Fatalf("tags were shared between organizations: %+v %+v", ownTags, otherTags)
	}

	// Into the organization it came from: names are taken, so "(2)".
	w = call(t, testCtx, http.MethodPost, "/api/content-packs/import", testCtx.apiKey, pack)
	expectStatus(t, w, http.StatusOK)
	result = contentPackImportResult{}
	decodeInto(t, w.Body.Bytes(), &result)
	if len(result.TemplatesImported) != 3 || len(result.Renamed) != 2 ||
		result.Renamed[0].Original != "Test Template" || result.Renamed[0].New != "Test Template (2)" ||
		result.Renamed[1].New != "Test Page (2)" {
		t.Fatalf("unexpected rename result: %+v", result)
	}
	original, _ := models.GetTemplate(1, own)
	if original.Name != "Test Template" || original.Subject != "Test subject" {
		t.Fatalf("the existing template was overwritten: %+v", original)
	}

	// One bad entry does not stop the rest.
	mixed := ContentPack{FormatVersion: "1", Templates: []PackTemplate{
		{Name: "Broken", Subject: "s", HTML: "{{.Nope"},
		{Name: "Fine", Subject: "s", Text: "t"},
		{Name: "", Subject: "s", Text: "t"},
	}}
	w = call(t, testCtx, http.MethodPost, "/api/content-packs/import", foreign.ApiKey, mixed)
	expectStatus(t, w, http.StatusOK)
	result = contentPackImportResult{}
	decodeInto(t, w.Body.Bytes(), &result)
	if len(result.TemplatesImported) != 1 || result.TemplatesImported[0] != "Fine" || len(result.Errors) != 2 {
		t.Fatalf("unexpected mixed result: %+v", result)
	}

	exported, importedEvents := 0, 0
	for _, e := range events() {
		switch e.Event {
		case audit.EventContentPackExported:
			exported++
			if e.OrganizationID != own {
				t.Fatalf("export logged for the wrong organization: %+v", e)
			}
		case audit.EventContentPackImported:
			importedEvents++
		}
	}
	if exported != 1 || importedEvents != 3 {
		t.Fatalf("expected 1 export and 3 import entries, got %d and %d", exported, importedEvents)
	}
}
