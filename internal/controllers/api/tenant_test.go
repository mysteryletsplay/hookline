package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	mid "github.com/hookline/hookline/internal/middleware"
	"github.com/hookline/hookline/internal/models"
)

// callIn is call with the organization header set, i.e. a request that
// asks to work inside the given organization.
func callIn(t *testing.T, testCtx *testContext, orgID int64, method, url, apiKey string, payload interface{}) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	if payload != nil {
		if err := json.NewEncoder(&body).Encode(payload); err != nil {
			t.Fatalf("error encoding payload: %v", err)
		}
	}
	r := httptest.NewRequest(method, url, &body)
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Authorization", fmt.Sprintf("Bearer %s", apiKey))
	r.Header.Set(mid.OrganizationHeader, strconv.FormatInt(orgID, 10))
	w := httptest.NewRecorder()
	testCtx.apiServer.ServeHTTP(w, r)
	return w
}

func decodeList(t *testing.T, w *httptest.ResponseRecorder) []map[string]interface{} {
	t.Helper()
	out := []map[string]interface{}{}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("error decoding list: %v (%s)", err, w.Body.String())
	}
	return out
}

var tenantListPaths = []string{"/api/templates/", "/api/pages/", "/api/groups/", "/api/smtp/", "/api/campaigns/"}

// Objects are shared inside an organization and invisible outside of it.
func TestObjectsBelongToTheOrganization(t *testing.T) {
	testCtx := setupTest(t)
	createTestData(t) // everything lives in the default organization
	defaultOrg := testCtx.admin.OrganizationId
	colleague := createUserInOrg(t, "colleague", models.RoleUser, defaultOrg)
	other := createOrg(t, "Tenant B")
	outsider := createUserInOrg(t, "tenant-b-admin", models.RoleAdmin, other.Id)

	for _, path := range tenantListPaths {
		w := call(t, testCtx, http.MethodGet, path, colleague.ApiKey, nil)
		expectStatus(t, w, http.StatusOK)
		if len(decodeList(t, w)) == 0 {
			t.Fatalf("%s: a member does not see the organization's objects", path)
		}
		w = call(t, testCtx, http.MethodGet, path, outsider.ApiKey, nil)
		if w.Code == http.StatusOK && len(decodeList(t, w)) != 0 {
			t.Fatalf("%s: another organization's objects were listed: %s", path, w.Body.String())
		}
	}
	for _, path := range []string{"/api/templates/1", "/api/pages/1", "/api/groups/1", "/api/smtp/1", "/api/campaigns/1"} {
		expectStatus(t, call(t, testCtx, http.MethodGet, path, colleague.ApiKey, nil), http.StatusOK)
		expectStatus(t, call(t, testCtx, http.MethodGet, path, outsider.ApiKey, nil), http.StatusNotFound)
		expectStatus(t, call(t, testCtx, http.MethodDelete, path, outsider.ApiKey, nil), http.StatusNotFound)
	}
	// Nothing was deleted by the refused requests.
	if _, err := models.GetTemplate(1, defaultOrg); err != nil {
		t.Fatalf("the template is gone: %v", err)
	}

	// An outsider cannot overwrite an object by naming its id either.
	page := models.Page{Id: 1, Name: "Hijacked", HTML: "<html>x</html>"}
	expectStatus(t, call(t, testCtx, http.MethodPut, "/api/pages/1", outsider.ApiKey, page), http.StatusNotFound)
	stored, err := models.GetPage(1, defaultOrg)
	if err != nil || stored.Name == "Hijacked" {
		t.Fatalf("the page was overwritten from another organization: %+v %v", stored, err)
	}

	// A campaign cannot reference another organization's objects.
	c := models.Campaign{
		Name:     "Cross-tenant",
		Template: models.Template{Name: "Test Template"},
		Page:     models.Page{Name: "Test Page"},
		SMTP:     models.SMTP{Name: "Test Page"},
		Groups:   []models.Group{{Name: "Test Group"}},
		URL:      "http://localhost",
	}
	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/campaigns/", outsider.ApiKey, c), http.StatusBadRequest)
}

// Only a Super Admin may choose the organization a request works in.
func TestOrganizationHeaderRequiresSuperAdmin(t *testing.T) {
	testCtx := setupTest(t)
	createTestData(t)
	defaultOrg := testCtx.admin.OrganizationId
	other := createOrg(t, "Tenant B")
	orgAdmin := createUserInOrg(t, "tenant-b-admin", models.RoleAdmin, other.Id)
	member := createUserInOrg(t, "tenant-b-user", models.RoleUser, other.Id)

	for _, u := range []models.User{orgAdmin, member} {
		for _, path := range tenantListPaths {
			expectStatus(t, callIn(t, testCtx, defaultOrg, http.MethodGet, path, u.ApiKey, nil), http.StatusForbidden)
		}
		expectStatus(t, callIn(t, testCtx, defaultOrg, http.MethodGet, "/api/campaigns/1", u.ApiKey, nil), http.StatusForbidden)
		expectStatus(t, callIn(t, testCtx, defaultOrg, http.MethodGet, "/api/reports/analytics", u.ApiKey, nil), http.StatusForbidden)
		// Naming one's own organization is fine.
		expectStatus(t, callIn(t, testCtx, other.Id, http.MethodGet, "/api/templates/", u.ApiKey, nil), http.StatusOK)
		expectStatus(t, call(t, testCtx, http.MethodGet, "/api/organizations/overview", u.ApiKey, nil), http.StatusForbidden)
	}
	expectStatus(t, callIn(t, testCtx, 9999, http.MethodGet, "/api/templates/", testCtx.apiKey, nil), http.StatusNotFound)

	r := httptest.NewRequest(http.MethodGet, "/api/templates/", nil)
	r.Header.Set("Authorization", "Bearer "+testCtx.apiKey)
	r.Header.Set(mid.OrganizationHeader, "abc")
	w := httptest.NewRecorder()
	testCtx.apiServer.ServeHTTP(w, r)
	expectStatus(t, w, http.StatusBadRequest)
}

// A Super Admin working inside an organization creates and sees that
// organization's objects, not those of their own.
func TestSuperAdminWorksInsideAnOrganization(t *testing.T) {
	testCtx := setupTest(t)
	createTestData(t)
	client := createOrg(t, "Client GmbH")
	clientUser := createUserInOrg(t, "client-user", models.RoleUser, client.Id)

	// Inside the client the default organization's objects are not there.
	w := callIn(t, testCtx, client.Id, http.MethodGet, "/api/templates/", testCtx.apiKey, nil)
	if w.Code == http.StatusOK && len(decodeList(t, w)) != 0 {
		t.Fatalf("the client organization shows foreign templates: %s", w.Body.String())
	}
	expectStatus(t, callIn(t, testCtx, client.Id, http.MethodGet, "/api/campaigns/1", testCtx.apiKey, nil), http.StatusNotFound)

	tpl := models.Template{Name: "Client template", Subject: "Hi", HTML: "<html>client</html>"}
	expectStatus(t, callIn(t, testCtx, client.Id, http.MethodPost, "/api/templates/", testCtx.apiKey, tpl), http.StatusCreated)
	// The same name may exist in two organizations.
	tpl.Name = "Test Template"
	expectStatus(t, callIn(t, testCtx, client.Id, http.MethodPost, "/api/templates/", testCtx.apiKey, tpl), http.StatusCreated)

	// The client's own user sees them; the default organization does not.
	w = call(t, testCtx, http.MethodGet, "/api/templates/", clientUser.ApiKey, nil)
	expectStatus(t, w, http.StatusOK)
	if got := len(decodeList(t, w)); got != 2 {
		t.Fatalf("expected the client user to see 2 templates, got %d", got)
	}
	w = call(t, testCtx, http.MethodGet, "/api/templates/", testCtx.apiKey, nil)
	expectStatus(t, w, http.StatusOK)
	if bytes.Contains(w.Body.Bytes(), []byte("Client template")) {
		t.Fatalf("the client's template leaked into the default organization")
	}

	// Editing keeps the object in the client organization.
	list := decodeList(t, callIn(t, testCtx, client.Id, http.MethodGet, "/api/templates/", testCtx.apiKey, nil))
	id := int64(list[0]["id"].(float64))
	edit := models.Template{Id: id, Name: "Renamed", Subject: "Hi", HTML: "<html>client</html>"}
	expectStatus(t, callIn(t, testCtx, client.Id, http.MethodPut, fmt.Sprintf("/api/templates/%d", id), testCtx.apiKey, edit), http.StatusOK)
	if _, err := models.GetTemplate(id, client.Id); err != nil {
		t.Fatalf("the edited template left its organization: %v", err)
	}

	w = callIn(t, testCtx, client.Id, http.MethodGet, "/api/organizations/me", testCtx.apiKey, nil)
	expectStatus(t, w, http.StatusOK)
	if !bytes.Contains(w.Body.Bytes(), []byte("Client GmbH")) {
		t.Fatalf("organizations/me does not follow the active organization: %s", w.Body.String())
	}

	w = call(t, testCtx, http.MethodGet, "/api/organizations/overview", testCtx.apiKey, nil)
	expectStatus(t, w, http.StatusOK)
	if got := len(decodeList(t, w)); got != 2 {
		t.Fatalf("expected 2 organizations in the overview, got %d", got)
	}
}

// Deleting a user keeps the organization's objects; deleting the
// organization removes them.
func TestOrganizationOwnsItsData(t *testing.T) {
	testCtx := setupTest(t)
	client := createOrg(t, "Client GmbH")
	clientUser := createUserInOrg(t, "client-user", models.RoleUser, client.Id)
	tpl := models.Template{Name: "Client template", Subject: "Hi", HTML: "<html>client</html>"}
	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/templates/", clientUser.ApiKey, tpl), http.StatusCreated)

	if err := models.DeleteUser(clientUser.Id); err != nil {
		t.Fatalf("error deleting user: %v", err)
	}
	ts, err := models.GetTemplates(client.Id)
	if err != nil || len(ts) != 1 {
		t.Fatalf("the organization's template did not survive its creator: %v %v", ts, err)
	}
	expectStatus(t, call(t, testCtx, http.MethodDelete, fmt.Sprintf("/api/organizations/%d", client.Id), testCtx.apiKey, nil), http.StatusOK)
	if ts, _ := models.GetTemplates(client.Id); len(ts) != 0 {
		t.Fatalf("the deleted organization left templates behind")
	}
}
