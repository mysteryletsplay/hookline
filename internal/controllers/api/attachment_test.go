package api

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"net/http"
	"strings"
	"testing"

	"github.com/hookline/hookline/internal/models"
)

func zipBase64(t *testing.T, parts map[string]string) string {
	t.Helper()
	buf := new(bytes.Buffer)
	w := zip.NewWriter(buf)
	for name, content := range parts {
		f, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes())
}

func TestAttachmentInspect(t *testing.T) {
	testCtx := setupTest(t)
	linked := zipBase64(t, map[string]string{"xl/drawings/_rels/drawing1.xml.rels": `<Relationship Target="https://hookline.example.com/track/attachment" TargetMode="External"/>`})

	w := call(t, testCtx, http.MethodPost, "/api/attachments/inspect", testCtx.apiKey, models.Attachment{Name: "Gehaltsliste.xlsx", Content: linked})
	expectStatus(t, w, http.StatusOK)
	var info models.AttachmentInfo
	decodeInto(t, w.Body.Bytes(), &info)
	if !info.Allowed || !info.Tracking || !info.TrackingPossible {
		t.Fatalf("unexpected inspection: %+v", info)
	}

	// A macro-enabled file with a macro project is allowed and reported.
	macro := zipBase64(t, map[string]string{
		"xl/drawings/_rels/drawing1.xml.rels": `<Relationship Target="https://hookline.example.com/track/attachment" TargetMode="External"/>`,
		"xl/vbaProject.bin":                   "\x00code",
	})
	w = call(t, testCtx, http.MethodPost, "/api/attachments/inspect", testCtx.apiKey, models.Attachment{Name: "Gehaltsliste.xlsm", Content: macro})
	expectStatus(t, w, http.StatusOK)
	decodeInto(t, w.Body.Bytes(), &info)
	if !info.Allowed || !info.Macros || !info.Tracking {
		t.Fatalf("a macro file was not accepted: %+v", info)
	}

	// The same macro project in a macro-free format is still refused.
	w = call(t, testCtx, http.MethodPost, "/api/attachments/inspect", testCtx.apiKey, models.Attachment{Name: "Gehaltsliste.xlsx", Content: macro})
	expectStatus(t, w, http.StatusOK)
	decodeInto(t, w.Body.Bytes(), &info)
	if info.Allowed || !strings.Contains(info.Message, "macros") {
		t.Fatalf("a macro in a .xlsx was not refused: %+v", info)
	}

	// The old binary formats stay refused.
	w = call(t, testCtx, http.MethodPost, "/api/attachments/inspect", testCtx.apiKey, models.Attachment{Name: "alt.doc", Content: "0M8R4KGxGuE="})
	expectStatus(t, w, http.StatusOK)
	decodeInto(t, w.Body.Bytes(), &info)
	if info.Allowed || !strings.Contains(info.Message, ".doc") {
		t.Fatalf("a .doc file was not refused: %+v", info)
	}

	// Only signed-in accounts that may change objects.
	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/attachments/inspect", "", models.Attachment{Name: "a.txt", Content: "YQ=="}), http.StatusUnauthorized)
	auditor := createUserInOrg(t, "inspect-auditor", models.RoleAuditor, testCtx.admin.OrganizationId)
	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/attachments/inspect", auditor.ApiKey, models.Attachment{Name: "a.txt", Content: "YQ=="}), http.StatusForbidden)
}

// A macro belongs in a macro format: the same macro project is refused in
// a .xlsx and accepted in a .xlsm.
func TestTemplateAttachmentMacroPolicy(t *testing.T) {
	testCtx := setupTest(t)
	macro := zipBase64(t, map[string]string{"xl/vbaProject.bin": "\x00"})
	tpl := models.Template{Name: "Macro", Subject: "x", Text: "x",
		Attachments: []models.Attachment{{Name: "Gehaltsliste.xlsx", Type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", Content: macro}}}
	w := call(t, testCtx, http.MethodPost, "/api/templates/", testCtx.apiKey, tpl)
	expectStatus(t, w, http.StatusBadRequest)
	if !strings.Contains(w.Body.String(), "macros") {
		t.Fatalf("unexpected message: %s", w.Body.String())
	}

	// A macro-enabled format carrying the same macro is accepted.
	tpl.Attachments[0].Name = "Gehaltsliste.xlsm"
	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/templates/", testCtx.apiKey, tpl), http.StatusCreated)

	pack := map[string]interface{}{"format_version": "1", "templates": []map[string]interface{}{{
		"name": "From a pack", "subject": "x", "text": "x",
		"attachments": []map[string]string{{"name": "setup.exe", "type": "application/octet-stream", "content": "TVo="}},
	}}}
	w = call(t, testCtx, http.MethodPost, "/api/content-packs/import", testCtx.apiKey, pack)
	if w.Code == http.StatusOK || w.Code == http.StatusCreated {
		if _, err := models.GetTemplateByName("From a pack", testCtx.admin.OrganizationId); err == nil {
			t.Fatal("a content pack brought in an .exe attachment")
		}
	}
}

// The attachment counter is part of a campaign's summary, which another
// organization cannot read.
func TestAttachmentStatsStayInOrganization(t *testing.T) {
	testCtx := setupTest(t)
	createTestData(t)
	campaigns, err := models.GetCampaigns(testCtx.admin.OrganizationId)
	if err != nil || len(campaigns) == 0 {
		t.Fatalf("no campaign: %v", err)
	}
	c := campaigns[0]
	r := c.Results[0]
	if err := r.HandleAttachmentOpened(models.EventDetails{}); err != nil {
		t.Fatal(err)
	}
	w := call(t, testCtx, http.MethodGet, "/api/campaigns/"+itoa(c.Id)+"/summary", testCtx.apiKey, nil)
	expectStatus(t, w, http.StatusOK)
	if !strings.Contains(w.Body.String(), `"attachment_opened": 1`) && !strings.Contains(w.Body.String(), `"attachment_opened":1`) {
		t.Fatalf("summary without the attachment count: %s", w.Body.String())
	}

	other := createOrg(t, "Other")
	stranger := createUserInOrg(t, "attachment-stranger", models.RoleAdmin, other.Id)
	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/campaigns/"+itoa(c.Id)+"/summary", stranger.ApiKey, nil), http.StatusNotFound)
	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/campaigns/"+itoa(c.Id)+"/results", stranger.ApiKey, nil), http.StatusNotFound)
}
