package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/hookline/hookline/internal/models"
)

func decodeInto(t *testing.T, body []byte, v interface{}) {
	t.Helper()
	if err := json.Unmarshal(body, v); err != nil {
		t.Fatalf("error decoding response: %v (%s)", err, body)
	}
}

func names(list []map[string]interface{}) []string {
	out := []string{}
	for _, item := range list {
		out = append(out, item["name"].(string))
	}
	return out
}

// Tags belong to one organization: they are managed there, filter its
// lists, and are invisible and unreachable from another one.
func TestTagsAPI(t *testing.T) {
	testCtx := setupTest(t)
	createTestData(t)
	own := testCtx.admin.OrganizationId
	other := createOrg(t, "Other Org")
	foreign := createUserInOrg(t, "foreign-admin", models.RoleAdmin, other.Id)
	auditor := createUserInOrg(t, "auditor", models.RoleAuditor, own)

	// Tag the template by updating it, the campaign through its own call.
	tpl, err := models.GetTemplate(1, own)
	if err != nil {
		t.Fatal(err)
	}
	tpl.Tags = []string{"Finance", "q3"}
	w := call(t, testCtx, http.MethodPut, "/api/templates/1", testCtx.apiKey, tpl)
	expectStatus(t, w, http.StatusOK)
	updated := models.Template{}
	decodeInto(t, w.Body.Bytes(), &updated)
	if strings.Join(updated.Tags, ",") != "Finance,q3" {
		t.Fatalf("template does not carry its tags: %s", w.Body.String())
	}
	second := models.Template{Name: "Untagged", Subject: "s", Text: "t"}
	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/templates/", testCtx.apiKey, second), http.StatusCreated)
	expectStatus(t, call(t, testCtx, http.MethodPut, "/api/campaigns/1/tags", testCtx.apiKey,
		map[string][]string{"tags": {"finance"}}), http.StatusOK)

	// The filter narrows lists; several tags are alternatives.
	w = call(t, testCtx, http.MethodGet, "/api/templates/?tag=FINANCE&tag=nothing", testCtx.apiKey, nil)
	expectStatus(t, w, http.StatusOK)
	if got := names(decodeList(t, w)); len(got) != 1 || got[0] != "Test Template" {
		t.Fatalf("unexpected filtered templates: %v", got)
	}
	if got := decodeList(t, call(t, testCtx, http.MethodGet, "/api/templates/", testCtx.apiKey, nil)); len(got) != 2 {
		t.Fatalf("expected both templates without a filter, got %d", len(got))
	}
	if got := decodeList(t, call(t, testCtx, http.MethodGet, "/api/pages/?tag=finance", testCtx.apiKey, nil)); len(got) != 0 {
		t.Fatalf("an untagged page passed the filter: %v", got)
	}
	summaries := models.CampaignSummaries{}
	w = call(t, testCtx, http.MethodGet, "/api/campaigns/summary?tag=finance", testCtx.apiKey, nil)
	decodeInto(t, w.Body.Bytes(), &summaries)
	if summaries.Total != 1 || len(summaries.Campaigns[0].Tags) != 1 {
		t.Fatalf("unexpected campaign summaries: %+v", summaries)
	}

	// The tag list, with usage counts; an auditor reads it and changes nothing.
	tags := []models.Tag{}
	w = call(t, testCtx, http.MethodGet, "/api/tags/", auditor.ApiKey, nil)
	expectStatus(t, w, http.StatusOK)
	decodeInto(t, w.Body.Bytes(), &tags)
	if len(tags) != 2 || tags[0].Name != "Finance" || tags[0].Count != 2 || tags[1].Count != 1 {
		t.Fatalf("unexpected tags: %+v", tags)
	}
	finance := "/api/tags/" + itoa(tags[0].Id)
	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/tags/", auditor.ApiKey, models.Tag{Name: "x"}), http.StatusForbidden)
	expectStatus(t, call(t, testCtx, http.MethodDelete, finance, auditor.ApiKey, nil), http.StatusForbidden)
	expectStatus(t, call(t, testCtx, http.MethodPut, "/api/campaigns/1/tags", auditor.ApiKey,
		map[string][]string{"tags": {}}), http.StatusForbidden)

	// The other organization sees none of it and reaches none of it.
	w = call(t, testCtx, http.MethodGet, "/api/tags/", foreign.ApiKey, nil)
	expectStatus(t, w, http.StatusOK)
	if strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatalf("foreign organization sees tags: %s", w.Body.String())
	}
	expectStatus(t, call(t, testCtx, http.MethodGet, finance, foreign.ApiKey, nil), http.StatusNotFound)
	expectStatus(t, call(t, testCtx, http.MethodPut, finance, foreign.ApiKey, models.Tag{Name: "stolen"}), http.StatusNotFound)
	expectStatus(t, call(t, testCtx, http.MethodDelete, finance, foreign.ApiKey, nil), http.StatusNotFound)
	expectStatus(t, call(t, testCtx, http.MethodPut, "/api/campaigns/1/tags", foreign.ApiKey,
		map[string][]string{"tags": {"stolen"}}), http.StatusNotFound)
	// The same name there is a tag of its own.
	w = call(t, testCtx, http.MethodPost, "/api/tags/", foreign.ApiKey, models.Tag{Name: "Finance", Color: "#112233"})
	expectStatus(t, w, http.StatusCreated)

	// Validation and conflicts.
	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/tags/", testCtx.apiKey, models.Tag{Name: "FINANCE"}), http.StatusConflict)
	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/tags/", testCtx.apiKey, models.Tag{Name: " "}), http.StatusBadRequest)
	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/tags/", testCtx.apiKey, models.Tag{Name: "x", Color: "blue"}), http.StatusBadRequest)
	tooMany := models.Template{Name: "Too many", Subject: "s", Text: "t"}
	for i := 0; i <= models.MaxTagsPerObject; i++ {
		tooMany.Tags = append(tooMany.Tags, "tag-"+itoa(int64(i)))
	}
	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/templates/", testCtx.apiKey, tooMany), http.StatusBadRequest)

	// Renaming shows on the objects; deleting detaches.
	expectStatus(t, call(t, testCtx, http.MethodPut, finance, testCtx.apiKey, models.Tag{Name: "Accounting", Color: "#ff8800"}), http.StatusOK)
	got, _ := models.GetTemplate(1, own)
	if strings.Join(got.Tags, ",") != "Accounting,q3" {
		t.Fatalf("rename did not reach the template: %v", got.Tags)
	}
	expectStatus(t, call(t, testCtx, http.MethodDelete, finance, testCtx.apiKey, nil), http.StatusOK)
	got, _ = models.GetTemplate(1, own)
	if strings.Join(got.Tags, ",") != "q3" {
		t.Fatalf("deleted tag is still on the template: %v", got.Tags)
	}
	foreignTags, _ := models.GetTags(other.Id)
	if len(foreignTags) != 1 || foreignTags[0].Name != "Finance" {
		t.Fatalf("the other organization's tag was touched: %+v", foreignTags)
	}
}
