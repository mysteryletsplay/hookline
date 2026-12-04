package api

import (
	"bufio"
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/hookline/hookline/internal/audit"
	"github.com/hookline/hookline/internal/models"
)

// captureAudit collects the audit log of a test.
func captureAudit(t *testing.T) func() []audit.Event {
	t.Helper()
	var buf bytes.Buffer
	t.Cleanup(audit.SetWriter(&buf))
	return func() []audit.Event {
		t.Helper()
		var events []audit.Event
		scanner := bufio.NewScanner(bytes.NewReader(buf.Bytes()))
		for scanner.Scan() {
			var e audit.Event
			if err := json.Unmarshal(scanner.Bytes(), &e); err != nil {
				t.Fatalf("audit log line is not JSON: %q (%v)", scanner.Text(), err)
			}
			events = append(events, e)
		}
		return events
	}
}

func findEvent(events []audit.Event, name string) *audit.Event {
	for i := range events {
		if events[i].Event == name {
			return &events[i]
		}
	}
	return nil
}

// An auditor reads everything in their own organization and changes
// nothing, with the web UI or with their API key.
func TestAuditorIsReadOnly(t *testing.T) {
	testCtx := setupTest(t)
	createTestData(t)
	auditor := createUserInOrg(t, "auditor", models.RoleAuditor, testCtx.admin.OrganizationId)

	for _, url := range []string{
		"/api/campaigns/", "/api/campaigns/summary", "/api/campaigns/1", "/api/campaigns/1/results",
		"/api/campaigns/1/summary", "/api/campaigns/1/positions", "/api/campaigns/1/export.pdf",
		"/api/campaigns/1/export.xlsx", "/api/reports/analytics", "/api/groups/", "/api/groups/1",
		"/api/templates/", "/api/pages/", "/api/smtp/", "/api/organizations/me",
	} {
		expectStatus(t, call(t, testCtx, http.MethodGet, url, auditor.ApiKey, nil), http.StatusOK)
	}

	writes := []struct {
		method, url string
		payload     interface{}
	}{
		{http.MethodPost, "/api/campaigns/", models.Campaign{Name: "by auditor"}},
		{http.MethodDelete, "/api/campaigns/1", nil},
		{http.MethodGet, "/api/campaigns/1/complete", nil},
		{http.MethodPost, "/api/groups/", models.Group{Name: "by auditor"}},
		{http.MethodPut, "/api/groups/1", models.Group{Id: 1, Name: "renamed"}},
		{http.MethodDelete, "/api/groups/1", nil},
		{http.MethodPost, "/api/templates/", models.Template{Name: "by auditor"}},
		{http.MethodDelete, "/api/templates/1", nil},
		{http.MethodPost, "/api/pages/", models.Page{Name: "by auditor"}},
		{http.MethodDelete, "/api/pages/1", nil},
		{http.MethodPost, "/api/smtp/", models.SMTP{Name: "by auditor"}},
		{http.MethodDelete, "/api/smtp/1", nil},
		{http.MethodPost, "/api/imap/", models.IMAP{}},
		{http.MethodPost, "/api/util/send_test_email", nil},
		{http.MethodPost, "/api/import/group", nil},
		{http.MethodPost, "/api/import/site", nil},
		{http.MethodGet, "/api/users/", nil},
		{http.MethodPost, "/api/users/", userRequest{Username: "x", Password: "Sup3r-Secret-Passw0rd", Role: models.RoleUser}},
		{http.MethodDelete, "/api/users/1", nil},
		{http.MethodGet, "/api/organizations/", nil},
		{http.MethodGet, "/api/webhooks/", nil},
	}
	for _, c := range writes {
		w := call(t, testCtx, c.method, c.url, auditor.ApiKey, c.payload)
		if w.Code != http.StatusForbidden {
			t.Errorf("%s %s: expected 403 for an auditor, got %d: %s", c.method, c.url, w.Code, w.Body.String())
		}
	}

	// Nothing was changed or completed.
	c, err := models.GetCampaign(1, testCtx.admin.OrganizationId)
	if err != nil || c.Status == models.CampaignComplete {
		t.Fatalf("campaign was touched by the auditor: status %q (%v)", c.Status, err)
	}
	if g, err := models.GetGroup(1, testCtx.admin.OrganizationId); err != nil || g.Name != "Test Group" {
		t.Fatalf("group was touched by the auditor: %+v (%v)", g, err)
	}
}

// The read-only role still maintains its own login, but cannot use that to
// promote itself.
func TestAuditorSelfService(t *testing.T) {
	testCtx := setupTest(t)
	auditor := createUserInOrg(t, "auditor", models.RoleAuditor, testCtx.admin.OrganizationId)
	self := "/api/users/" + itoa(auditor.Id)

	expectStatus(t, call(t, testCtx, http.MethodPut, self, auditor.ApiKey,
		userRequest{Username: "auditor", Role: models.RoleAuditor, Password: "Sup3r-Secret-Passw0rd"}), http.StatusOK)

	for _, role := range []string{models.RoleUser, models.RoleAdmin, models.RoleSuperAdmin} {
		w := call(t, testCtx, http.MethodPut, self, auditor.ApiKey, userRequest{Username: "auditor", Role: role})
		if w.Code == http.StatusOK {
			t.Fatalf("auditor promoted itself to %s", role)
		}
	}
	// Another account stays out of reach.
	expectStatus(t, call(t, testCtx, http.MethodPut, "/api/users/1", auditor.ApiKey,
		userRequest{Username: "admin", Role: models.RoleSuperAdmin, Password: "Sup3r-Secret-Passw0rd"}), http.StatusForbidden)
	// Deleting the own account is not part of maintaining a login.
	expectStatus(t, call(t, testCtx, http.MethodDelete, self, auditor.ApiKey, nil), http.StatusForbidden)

	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/reset", auditor.ApiKey, nil), http.StatusOK)
	after, err := models.GetUser(auditor.Id)
	if err != nil || after.ApiKey == auditor.ApiKey || after.Role.Slug != models.RoleAuditor {
		t.Fatalf("unexpected auditor after self-service: %+v (%v)", after, err)
	}
}

// An auditor never sees another organization, and is not shown stored
// credentials in their own.
func TestAuditorStaysInsideTheOrganization(t *testing.T) {
	testCtx := setupTest(t)
	createTestData(t)
	smtp, err := models.GetSMTP(1, testCtx.admin.OrganizationId)
	if err != nil {
		t.Fatal(err)
	}
	smtp.Username, smtp.Password = "relay-user", "relay-secret"
	if err := models.PutSMTP(&smtp); err != nil {
		t.Fatal(err)
	}
	other := createOrg(t, "Other Org")
	foreign := createUserInOrg(t, "foreign-auditor", models.RoleAuditor, other.Id)
	own := createUserInOrg(t, "own-auditor", models.RoleAuditor, testCtx.admin.OrganizationId)

	for _, url := range []string{"/api/campaigns/", "/api/groups/", "/api/templates/", "/api/pages/", "/api/smtp/"} {
		w := call(t, testCtx, http.MethodGet, url, foreign.ApiKey, nil)
		expectStatus(t, w, http.StatusOK)
		if list := decodeList(t, w); len(list) != 0 {
			t.Fatalf("%s: auditor of another organization sees %d objects", url, len(list))
		}
	}
	for _, url := range []string{
		"/api/campaigns/1", "/api/campaigns/1/results", "/api/campaigns/1/summary", "/api/campaigns/1/export.pdf",
		"/api/campaigns/1/export.xlsx", "/api/groups/1", "/api/templates/1", "/api/pages/1", "/api/smtp/1",
	} {
		expectStatus(t, call(t, testCtx, http.MethodGet, url, foreign.ApiKey, nil), http.StatusNotFound)
	}
	expectStatus(t, callIn(t, testCtx, testCtx.admin.OrganizationId, http.MethodGet, "/api/campaigns/", foreign.ApiKey, nil), http.StatusForbidden)

	for _, url := range []string{"/api/smtp/", "/api/smtp/1", "/api/campaigns/1"} {
		w := call(t, testCtx, http.MethodGet, url, own.ApiKey, nil)
		expectStatus(t, w, http.StatusOK)
		if strings.Contains(w.Body.String(), "relay-secret") {
			t.Fatalf("%s shows the sending profile password to an auditor", url)
		}
	}
	// An account that edits sending profiles still gets it.
	if w := call(t, testCtx, http.MethodGet, "/api/smtp/1", testCtx.apiKey, nil); !strings.Contains(w.Body.String(), "relay-secret") {
		t.Fatalf("expected the password for an editing account: %s", w.Body.String())
	}
}

// Every entry names the organization it happened in, and an entry of one
// organization never carries data of another.
func TestAuditLogRecordsOrganization(t *testing.T) {
	testCtx := setupTest(t)
	events := captureAudit(t)
	createTestData(t)
	other := createOrg(t, "Other Org")

	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/campaigns/1/export.pdf", testCtx.apiKey, nil), http.StatusOK)
	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/campaigns/1/export.xlsx", testCtx.apiKey, nil), http.StatusOK)
	// The Super Admin moves into the other organization and back.
	expectStatus(t, callIn(t, testCtx, other.Id, http.MethodGet, "/api/campaigns/", testCtx.apiKey, nil), http.StatusOK)
	expectStatus(t, callIn(t, testCtx, other.Id, http.MethodGet, "/api/groups/", testCtx.apiKey, nil), http.StatusOK)
	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/campaigns/1/complete", testCtx.apiKey, nil), http.StatusOK)
	expectStatus(t, call(t, testCtx, http.MethodDelete, "/api/campaigns/1", testCtx.apiKey, nil), http.StatusOK)

	w := call(t, testCtx, http.MethodPost, "/api/organizations/", testCtx.apiKey, models.Organization{Name: "Third Org"})
	expectStatus(t, w, http.StatusCreated)
	var third models.Organization
	if err := json.Unmarshal(w.Body.Bytes(), &third); err != nil {
		t.Fatal(err)
	}
	third.Name = "Third Org renamed"
	expectStatus(t, call(t, testCtx, http.MethodPut, "/api/organizations/"+itoa(third.Id), testCtx.apiKey, third), http.StatusOK)
	expectStatus(t, call(t, testCtx, http.MethodDelete, "/api/organizations/"+itoa(third.Id), testCtx.apiKey, nil), http.StatusOK)

	w = callIn(t, testCtx, other.Id, http.MethodPost, "/api/users/", testCtx.apiKey,
		userRequest{Username: "other-auditor", Password: "Sup3r-Secret-Passw0rd", Role: models.RoleAuditor, OrganizationId: other.Id})
	expectStatus(t, w, http.StatusOK)

	got := events()
	own := testCtx.admin.OrganizationId
	exports := 0
	switches := 0
	for _, e := range got {
		if e.Time.IsZero() || e.Outcome == "" {
			t.Fatalf("incomplete audit entry: %+v", e)
		}
		switch e.Event {
		case audit.EventCampaignExported:
			exports++
			if e.OrganizationID != own || e.Target == nil || e.Target.ID != 1 || e.Actor == nil || e.Actor.Username != "admin" {
				t.Fatalf("unexpected export entry: %+v", e)
			}
		case audit.EventOrganizationSwitched:
			switches++
		}
	}
	if exports != 2 {
		t.Fatalf("expected 2 export entries, got %d", exports)
	}
	// Into the other organization, back, and in again to create the user.
	// The two consecutive requests there are a single switch.
	if switches != 3 {
		t.Fatalf("expected 3 organization switches, got %d", switches)
	}
	if e := findEvent(got, audit.EventOrganizationSwitched); e.OrganizationID != other.Id || e.Details["from"] != float64(own) {
		t.Fatalf("unexpected switch entry: %+v", e)
	}
	for name, oid := range map[string]int64{
		audit.EventCampaignCompleted:    own,
		audit.EventCampaignDeleted:      own,
		audit.EventOrganizationCreated:  third.Id,
		audit.EventOrganizationModified: third.Id,
		audit.EventOrganizationDeleted:  third.Id,
		audit.EventUserCreated:          other.Id,
	} {
		e := findEvent(got, name)
		if e == nil {
			t.Fatalf("no %s entry in the audit log", name)
		}
		if e.OrganizationID != oid {
			t.Fatalf("%s: expected organization %d, got %d", name, oid, e.OrganizationID)
		}
	}
}

func TestAuditLogRecordsLogins(t *testing.T) {
	testCtx := setupTest(t)
	events := captureAudit(t)

	loginAs(t, testCtx, loginRequest{Username: "nobody", Password: "wrong"})
	loginAs(t, testCtx, loginRequest{Username: "admin", Password: "wrong"})
	got := events()
	if len(got) != 2 {
		t.Fatalf("expected 2 entries, got %+v", got)
	}
	if got[0].Reason != audit.ReasonUnknownUser || got[0].OrganizationID != 0 || got[0].Actor.Username != "nobody" {
		t.Fatalf("unexpected entry for an unknown user: %+v", got[0])
	}
	if got[1].Reason != audit.ReasonInvalidPassword || got[1].OrganizationID != testCtx.admin.OrganizationId || got[1].Actor.ID != testCtx.admin.Id {
		t.Fatalf("unexpected entry for a wrong password: %+v", got[1])
	}
	for _, e := range got {
		if e.Event != audit.EventLoginFailure || e.Outcome != audit.OutcomeFailure {
			t.Fatalf("unexpected entry: %+v", e)
		}
	}
	raw, _ := json.Marshal(got)
	if strings.Contains(string(raw), "wrong") {
		t.Fatal("the audit log contains a submitted password")
	}
}
