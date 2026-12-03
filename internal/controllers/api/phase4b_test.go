package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/hookline/hookline/internal/audit"
	"github.com/hookline/hookline/internal/crypto"
	"github.com/hookline/hookline/internal/models"
)

// Anonymizing is a write inside one organization: not for an auditor, not
// for another organization, and only once the campaign is over.
func TestCampaignScrubEndpoint(t *testing.T) {
	testCtx := setupTest(t)
	events := captureAudit(t)
	createTestData(t)
	own := testCtx.admin.OrganizationId
	other := createOrg(t, "Other Org")
	foreign := createUserInOrg(t, "foreign-admin", models.RoleAdmin, other.Id)
	auditor := createUserInOrg(t, "auditor", models.RoleAuditor, own)

	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/campaigns/1/scrub", foreign.ApiKey, nil), http.StatusNotFound)
	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/campaigns/1/complete", foreign.ApiKey, nil), http.StatusNotFound)
	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/campaigns/1/scrub", auditor.ApiKey, nil), http.StatusForbidden)
	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/campaigns/1/scrub", testCtx.apiKey, nil), http.StatusMethodNotAllowed)
	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/campaigns/1/scrub", testCtx.apiKey, nil), http.StatusConflict)

	c, err := models.GetCampaign(1, own)
	if err != nil || c.Anonymized() || c.Status == models.CampaignComplete || !strings.Contains(c.Results[0].Email, "@example.com") {
		t.Fatalf("campaign was touched by a refused request: %+v (%v)", c, err)
	}

	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/campaigns/1/complete", testCtx.apiKey, nil), http.StatusOK)
	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/campaigns/1/scrub", testCtx.apiKey, nil), http.StatusOK)
	// A second request is harmless and not logged again.
	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/campaigns/1/scrub", testCtx.apiKey, nil), http.StatusOK)

	w := call(t, testCtx, http.MethodGet, "/api/campaigns/1/results", auditor.ApiKey, nil)
	expectStatus(t, w, http.StatusOK)
	if strings.Contains(w.Body.String(), "@example.com") || !strings.Contains(w.Body.String(), `"scrubbed_date"`) {
		t.Fatalf("results still name the recipients: %s", w.Body.String())
	}
	for _, url := range []string{"/api/campaigns/1/export.pdf", "/api/campaigns/1/export.xlsx", "/api/campaigns/1/summary"} {
		expectStatus(t, call(t, testCtx, http.MethodGet, url, testCtx.apiKey, nil), http.StatusOK)
	}

	scrubbed := 0
	for _, e := range events() {
		if e.Event == audit.EventCampaignScrubbed {
			scrubbed++
			if e.OrganizationID != own || e.Target == nil || e.Target.ID != 1 || e.Target.Name != "Test campaign" {
				t.Fatalf("unexpected audit entry: %+v", e)
			}
		}
	}
	if scrubbed != 1 {
		t.Fatalf("expected one campaign_scrubbed entry, got %d", scrubbed)
	}
}

func TestAnonymousCampaignOptionsViaAPI(t *testing.T) {
	testCtx := setupTest(t)
	events := captureAudit(t)
	createTestData(t)
	c := models.Campaign{Name: "Anonymous", ScrubOnComplete: true, AutoCompleteAfterDays: 14,
		Template: models.Template{Name: "Test Template"}, Page: models.Page{Name: "Test Page"},
		SMTP: models.SMTP{Name: "Test Page"}, Groups: []models.Group{{Name: "Test Group"}},
		URL: "http://localhost", LaunchDate: time.Now().Add(24 * time.Hour)}
	w := call(t, testCtx, http.MethodPost, "/api/campaigns/", testCtx.apiKey, c)
	expectStatus(t, w, http.StatusCreated)
	created := models.Campaign{}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if !created.ScrubOnComplete || created.AutoCompleteAfterDays != 14 || created.ScrubbedDate != nil {
		t.Fatalf("unexpected campaign: %+v", created)
	}
	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/campaigns/"+itoa(created.Id)+"/complete", testCtx.apiKey, nil), http.StatusOK)
	got, err := models.GetCampaign(created.Id, testCtx.admin.OrganizationId)
	if err != nil || !got.Anonymized() {
		t.Fatalf("expected the campaign to be anonymized on completion: %+v (%v)", got.ScrubbedDate, err)
	}
	if e := findEvent(events(), audit.EventCampaignScrubbed); e == nil || e.Details["on_complete"] != true {
		t.Fatalf("no campaign_scrubbed entry for the completion: %+v", e)
	}
}

func saveOAuthMailbox(t *testing.T, testCtx *testContext, apiKey string) {
	t.Helper()
	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/imap/", apiKey, map[string]interface{}{
		"enabled": true, "host": "localhost", "port": "993", "username": "reports@example.com", "tls": true,
		"auth_type": "oauth2", "oauth_provider": "google", "oauth_client_id": "client-1", "oauth_client_secret": "client-secret-value",
	}), http.StatusCreated)
}

// startOAuth begins a sign-in and returns the state the provider would
// hand back.
func startOAuth(t *testing.T, testCtx *testContext, apiKey string) string {
	t.Helper()
	w := call(t, testCtx, http.MethodPost, "/api/imap/oauth/authorize", apiKey, map[string]string{"origin": "https://hookline.example.com"})
	expectStatus(t, w, http.StatusOK)
	resp := oauthAuthorizeResponse{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(resp.URL)
	if err != nil {
		t.Fatal(err)
	}
	if resp.RedirectURI != "https://hookline.example.com/api/imap/oauth/callback" || u.Query().Get("redirect_uri") != resp.RedirectURI ||
		u.Query().Get("client_id") != "client-1" || u.Query().Get("state") == "" {
		t.Fatalf("unexpected authorize response: %+v", resp)
	}
	if strings.Contains(resp.URL, "client-secret-value") {
		t.Fatal("the consent URL contains the client secret")
	}
	return u.Query().Get("state")
}

func TestIMAPOAuthFlow(t *testing.T) {
	testCtx := setupTest(t)
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(crypto.SetKeyForTesting(key))

	// A token endpoint standing in for the provider.
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"access_token": "access-token-value", "refresh_token": "refresh-token-value", "token_type": "Bearer", "expires_in": 3600})
	}))
	t.Cleanup(provider.Close)
	t.Cleanup(models.UseOAuthProviderForTesting(provider.URL+"/authorize", provider.URL+"/token", provider.Client()))

	user := createUserInOrg(t, "operator", models.RoleUser, testCtx.admin.OrganizationId)

	// Nothing to connect before OAuth2 settings are saved.
	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/imap/oauth/authorize", user.ApiKey,
		map[string]string{"origin": "https://hookline.example.com"}), http.StatusBadRequest)
	saveOAuthMailbox(t, testCtx, user.ApiKey)
	for _, origin := range []string{"", "javascript:alert(1)", "https://hookline.example.com/evil?x=1", "ftp://hookline.example.com", "https://user@hookline.example.com"} {
		expectStatus(t, call(t, testCtx, http.MethodPost, "/api/imap/oauth/authorize", user.ApiKey,
			map[string]string{"origin": origin}), http.StatusBadRequest)
	}

	callback := func(query string) *httptest.ResponseRecorder {
		// The provider's redirect carries no API key.
		return call(t, testCtx, http.MethodGet, "/api/imap/oauth/callback?"+query, "", nil)
	}
	connected := func(u models.User) bool {
		t.Helper()
		ims, err := models.GetIMAP(u.Id)
		if err != nil {
			t.Fatal(err)
		}
		return len(ims) == 1 && ims[0].OAuthConnected
	}

	// An unknown state is refused and leads nowhere.
	w := callback("state=made-up&code=the-code")
	expectStatus(t, w, http.StatusBadRequest)
	if w.Header().Get("Location") != "" {
		t.Fatal("an unknown state must not redirect")
	}

	// Starting again invalidates the earlier state of the same user.
	stale := startOAuth(t, testCtx, user.ApiKey)
	state := startOAuth(t, testCtx, user.ApiKey)
	expectStatus(t, callback("state="+stale+"&code=the-code"), http.StatusBadRequest)

	// A refusal at the provider uses the state up without connecting.
	denied := callback("state=" + state + "&error=access_denied")
	expectStatus(t, denied, http.StatusFound)
	if loc := denied.Header().Get("Location"); loc != "https://hookline.example.com/settings?tab=mailbox&oauth=denied" {
		t.Fatalf("unexpected redirect %q", loc)
	}
	expectStatus(t, callback("state="+state+"&code=the-code"), http.StatusBadRequest)
	if connected(user) {
		t.Fatal("a refused sign-in connected the mailbox")
	}

	// An expired state is refused.
	state = startOAuth(t, testCtx, user.ApiKey)
	testCtx.apiServer.oauthStates.expireAllForTesting()
	expectStatus(t, callback("state="+state+"&code=the-code"), http.StatusBadRequest)

	// The real thing: the mailbox of the user who started it is connected,
	// and the state cannot be used again.
	state = startOAuth(t, testCtx, user.ApiKey)
	ok := callback("state=" + state + "&code=the-code")
	expectStatus(t, ok, http.StatusFound)
	if loc := ok.Header().Get("Location"); loc != "https://hookline.example.com/settings?tab=mailbox&oauth=connected" {
		t.Fatalf("unexpected redirect %q", loc)
	}
	if !connected(user) || connected(testCtx.admin) {
		t.Fatal("expected exactly the mailbox of the user who started the sign-in to be connected")
	}
	expectStatus(t, callback("state="+state+"&code=the-code"), http.StatusBadRequest)

	// The settings never return the secret or the tokens.
	w = call(t, testCtx, http.MethodGet, "/api/imap/", user.ApiKey, nil)
	expectStatus(t, w, http.StatusOK)
	body := w.Body.String()
	for _, secret := range []string{"client-secret-value", "access-token-value", "refresh-token-value", crypto.Prefix} {
		if strings.Contains(body, secret) {
			t.Fatalf("GET /api/imap/ leaks %q: %s", secret, body)
		}
	}
	if !strings.Contains(body, `"oauth_connected": true`) || !strings.Contains(body, `"oauth_client_secret_set": true`) {
		t.Fatalf("unexpected mailbox settings: %s", body)
	}
	// Another account sees nothing of it.
	w = call(t, testCtx, http.MethodGet, "/api/imap/", testCtx.apiKey, nil)
	if strings.Contains(w.Body.String(), "reports@example.com") {
		t.Fatalf("the mailbox of another user is visible: %s", w.Body.String())
	}

	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/imap/oauth/disconnect", user.ApiKey, nil), http.StatusOK)
	if connected(user) {
		t.Fatal("the mailbox is still connected after disconnecting")
	}
}

func TestIMAPOAuthNeedsEncryptionKey(t *testing.T) {
	testCtx := setupTest(t)
	t.Cleanup(crypto.SetKeyForTesting(""))
	w := call(t, testCtx, http.MethodPost, "/api/imap/", testCtx.apiKey, map[string]interface{}{
		"enabled": true, "host": "localhost", "port": "993", "username": "reports@example.com",
		"auth_type": "oauth2", "oauth_provider": "google", "oauth_client_id": "client-1", "oauth_client_secret": "client-secret-value",
	})
	expectStatus(t, w, http.StatusBadRequest)
	if !strings.Contains(w.Body.String(), crypto.KeyEnvVar) {
		t.Fatalf("expected the error to name the missing key: %s", w.Body.String())
	}
}
