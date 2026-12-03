package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"github.com/hookline/hookline/internal/models"
)

// Names are unique within an organization, not across the instance.
func TestNamesAreUniquePerOrganization(t *testing.T) {
	testCtx := setupTest(t)
	createTestData(t)
	other := createOrg(t, "Other Org")
	own := testCtx.admin.OrganizationId

	second := models.Template{Name: "Second Template", Subject: "s", Text: "t"}
	w := call(t, testCtx, http.MethodPost, "/api/templates/", testCtx.apiKey, second)
	expectStatus(t, w, http.StatusCreated)
	if err := json.Unmarshal(w.Body.Bytes(), &second); err != nil {
		t.Fatal(err)
	}
	second.Name = "Test Template"
	expectStatus(t, call(t, testCtx, http.MethodPut, "/api/templates/"+itoa(second.Id), testCtx.apiKey, second), http.StatusConflict)
	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/templates/", testCtx.apiKey,
		models.Template{Name: "Test Template", Subject: "s", Text: "t"}), http.StatusConflict)

	if err := models.PostPage(&models.Page{Name: "Second Page", HTML: "<html></html>", UserId: 1, OrganizationId: own}); err != nil {
		t.Fatal(err)
	}
	expectStatus(t, call(t, testCtx, http.MethodPut, "/api/pages/2", testCtx.apiKey,
		models.Page{Id: 2, Name: "Test Page", HTML: "<html></html>"}), http.StatusConflict)

	if err := models.PostSMTP(&models.SMTP{Name: "Second Profile", Host: "example.com", FromAddress: "a@example.com", UserId: 1, OrganizationId: own}); err != nil {
		t.Fatal(err)
	}
	expectStatus(t, call(t, testCtx, http.MethodPut, "/api/smtp/2", testCtx.apiKey,
		models.SMTP{Id: 2, Name: "Test Page", Host: "example.com", FromAddress: "a@example.com"}), http.StatusConflict)

	group := models.Group{Name: "Second Group", UserId: 1, OrganizationId: own,
		Targets: []models.Target{{BaseRecipient: models.BaseRecipient{Email: "x@example.com"}}}}
	if err := models.PostGroup(&group); err != nil {
		t.Fatal(err)
	}
	group.Name = "Test Group"
	expectStatus(t, call(t, testCtx, http.MethodPut, "/api/groups/"+itoa(group.Id), testCtx.apiKey, group), http.StatusConflict)

	// The same names are free in another organization.
	expectStatus(t, callIn(t, testCtx, other.Id, http.MethodPost, "/api/templates/", testCtx.apiKey,
		models.Template{Name: "Test Template", Subject: "s", Text: "t"}), http.StatusCreated)
	expectStatus(t, callIn(t, testCtx, other.Id, http.MethodPost, "/api/pages/", testCtx.apiKey,
		models.Page{Name: "Test Page", HTML: "<html></html>"}), http.StatusCreated)
	expectStatus(t, callIn(t, testCtx, other.Id, http.MethodPost, "/api/smtp/", testCtx.apiKey,
		models.SMTP{Name: "Test Page", Host: "example.com", FromAddress: "a@example.com"}), http.StatusCreated)
	expectStatus(t, callIn(t, testCtx, other.Id, http.MethodPost, "/api/groups/", testCtx.apiKey,
		models.Group{Name: "Test Group", Targets: []models.Target{{BaseRecipient: models.BaseRecipient{Email: "x@example.com"}}}}), http.StatusCreated)
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}
