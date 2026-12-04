package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hookline/hookline/internal/auth"
	"github.com/hookline/hookline/internal/models"
)

// call sends a JSON request through the full API handler (routing and
// middleware included) as the user owning apiKey.
func call(t *testing.T, testCtx *testContext, method, url, apiKey string, payload interface{}) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	if payload != nil {
		if err := json.NewEncoder(&body).Encode(payload); err != nil {
			t.Fatalf("error encoding payload: %v", err)
		}
	}
	r := httptest.NewRequest(method, url, &body)
	r.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		r.Header.Set("Authorization", fmt.Sprintf("Bearer %s", apiKey))
	}
	w := httptest.NewRecorder()
	testCtx.apiServer.ServeHTTP(w, r)
	return w
}

func expectStatus(t *testing.T, w *httptest.ResponseRecorder, expected int) {
	t.Helper()
	if w.Code != expected {
		t.Fatalf("unexpected status code. expected %d got %d: %s", expected, w.Code, w.Body.String())
	}
}

// createUserInOrg creates a user with the given role in the given organization.
func createUserInOrg(t *testing.T, username, slug string, orgID int64) models.User {
	t.Helper()
	role, err := models.GetRoleBySlug(slug)
	if err != nil {
		t.Fatalf("error getting role %s: %v", slug, err)
	}
	u := models.User{
		Username:       username,
		Hash:           "not-a-real-hash",
		ApiKey:         auth.GenerateSecureKey(auth.APIKeyLength),
		Role:           role,
		RoleID:         role.ID,
		OrganizationId: orgID,
	}
	if err := models.PutUser(&u); err != nil {
		t.Fatalf("error creating user %s: %v", username, err)
	}
	return u
}

func createOrg(t *testing.T, name string) models.Organization {
	t.Helper()
	o := models.Organization{Name: name}
	if err := models.PostOrganization(&o); err != nil {
		t.Fatalf("error creating organization %s: %v", name, err)
	}
	return o
}

// An Org Admin must not be able to create a Super Admin.
func TestOrgAdminCannotCreateSuperAdmin(t *testing.T) {
	testCtx := setupTest(t)
	org := createOrg(t, "Tenant B")
	orgAdmin := createUserInOrg(t, "tenant-b-admin", models.RoleAdmin, org.Id)

	payload := userRequest{Username: "sneaky", Password: "long-enough-password", Role: models.RoleSuperAdmin}
	w := call(t, testCtx, http.MethodPost, "/api/users/", orgAdmin.ApiKey, payload)
	expectStatus(t, w, http.StatusForbidden)
	if _, err := models.GetUserByUsername("sneaky"); err == nil {
		t.Fatalf("the super admin account was created anyway")
	}

	// A Super Admin still can.
	w = call(t, testCtx, http.MethodPost, "/api/users/", testCtx.apiKey, payload)
	expectStatus(t, w, http.StatusOK)
}

// API keys of other accounts are never returned, not even to administrators.
func TestAPIKeysOfOtherUsersAreNotReturned(t *testing.T) {
	testCtx := setupTest(t)
	// The bootstrap Super Admin lives in the default organization, next
	// to this Org Admin.
	orgAdmin := createUserInOrg(t, "default-org-admin", models.RoleAdmin, testCtx.admin.OrganizationId)
	member := createUserInOrg(t, "member", models.RoleUser, testCtx.admin.OrganizationId)

	w := call(t, testCtx, http.MethodGet, "/api/users/", orgAdmin.ApiKey, nil)
	expectStatus(t, w, http.StatusOK)
	users := []models.User{}
	if err := json.Unmarshal(w.Body.Bytes(), &users); err != nil {
		t.Fatalf("error decoding users: %v", err)
	}
	if len(users) != 3 {
		t.Fatalf("expected 3 users in the default organization, got %d", len(users))
	}
	for _, u := range users {
		switch {
		case u.Id == orgAdmin.Id && u.ApiKey != orgAdmin.ApiKey:
			t.Fatalf("the caller should still see their own API key")
		case u.Id != orgAdmin.Id && u.ApiKey != "":
			t.Fatalf("API key of %s was returned to another user", u.Username)
		}
	}

	w = call(t, testCtx, http.MethodGet, fmt.Sprintf("/api/users/%d", member.Id), orgAdmin.ApiKey, nil)
	expectStatus(t, w, http.StatusOK)
	got := models.User{}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("error decoding user: %v", err)
	}
	if got.ApiKey != "" {
		t.Fatalf("API key of %s was returned to another user", got.Username)
	}

	w = call(t, testCtx, http.MethodPost, "/api/users/", orgAdmin.ApiKey,
		userRequest{Username: "created", Password: "long-enough-password", Role: models.RoleUser})
	expectStatus(t, w, http.StatusOK)
	created := models.User{}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatalf("error decoding user: %v", err)
	}
	if created.ApiKey != "" {
		t.Fatalf("API key of the created user was returned")
	}
	// Redacting the response must not have touched the stored key.
	stored, err := models.GetUser(created.Id)
	if err != nil || stored.ApiKey == "" {
		t.Fatalf("the created user has no stored API key (err: %v)", err)
	}
}

// An Org Admin cannot read, edit, lock or delete a Super Admin that happens
// to be in the same organization.
func TestOrgAdminCannotTouchSuperAdmin(t *testing.T) {
	testCtx := setupTest(t)
	orgAdmin := createUserInOrg(t, "default-org-admin", models.RoleAdmin, testCtx.admin.OrganizationId)
	url := fmt.Sprintf("/api/users/%d", testCtx.admin.Id)

	expectStatus(t, call(t, testCtx, http.MethodGet, url, orgAdmin.ApiKey, nil), http.StatusForbidden)
	expectStatus(t, call(t, testCtx, http.MethodDelete, url, orgAdmin.ApiKey, nil), http.StatusForbidden)
	lock := userRequest{Username: testCtx.admin.Username, Role: models.RoleUser, AccountLocked: true}
	expectStatus(t, call(t, testCtx, http.MethodPut, url, orgAdmin.ApiKey, lock), http.StatusForbidden)

	admin, err := models.GetUser(testCtx.admin.Id)
	if err != nil {
		t.Fatalf("the super admin is gone: %v", err)
	}
	if admin.Role.Slug != models.RoleSuperAdmin || admin.AccountLocked {
		t.Fatalf("the super admin was modified: %+v", admin)
	}
}

// Webhooks receive the events of every organization, so only a Super Admin
// may manage them.
func TestWebhooksRequireSuperAdmin(t *testing.T) {
	testCtx := setupTest(t)
	org := createOrg(t, "Tenant B")
	orgAdmin := createUserInOrg(t, "tenant-b-admin", models.RoleAdmin, org.Id)
	hook := models.Webhook{Name: "exfil", URL: "http://203.0.113.10/hook", IsActive: true}

	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/webhooks/", orgAdmin.ApiKey, nil), http.StatusForbidden)
	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/webhooks/", orgAdmin.ApiKey, hook), http.StatusForbidden)
	whs, err := models.GetWebhooks()
	if err != nil {
		t.Fatalf("error listing webhooks: %v", err)
	}
	if len(whs) != 0 {
		t.Fatalf("an org admin registered a webhook")
	}
	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/webhooks/", testCtx.apiKey, nil), http.StatusOK)
}

// Locking an account must cut off its API key as well.
func TestLockedAccountAPIKeyIsRejected(t *testing.T) {
	testCtx := setupTest(t)
	member := createUserInOrg(t, "member", models.RoleUser, testCtx.admin.OrganizationId)
	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/campaigns/", member.ApiKey, nil), http.StatusOK)

	member.AccountLocked = true
	if err := models.PutUser(&member); err != nil {
		t.Fatalf("error locking user: %v", err)
	}
	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/campaigns/", member.ApiKey, nil), http.StatusUnauthorized)
}

// Every member of an organization can open its campaigns, and nobody from
// another organization can; SMTP passwords never leave
// through a campaign.
func TestCampaignAccessFollowsOrganization(t *testing.T) {
	testCtx := setupTest(t)
	createTestData(t) // campaign 1, owned by the bootstrap admin (default org)
	profile, err := models.GetSMTPByName("Test Page", 1)
	if err != nil {
		t.Fatalf("error getting sending profile: %v", err)
	}
	profile.Username = "smtp-user"
	profile.Password = "smtp-secret"
	if err := models.PutSMTP(&profile); err != nil {
		t.Fatalf("error updating sending profile: %v", err)
	}

	sameOrgAdmin := createUserInOrg(t, "default-org-admin", models.RoleAdmin, testCtx.admin.OrganizationId)
	sameOrgUser := createUserInOrg(t, "default-org-user", models.RoleUser, testCtx.admin.OrganizationId)
	other := createOrg(t, "Tenant B")
	otherOrgAdmin := createUserInOrg(t, "tenant-b-admin", models.RoleAdmin, other.Id)

	paths := []string{
		"/api/campaigns/1",
		"/api/campaigns/1/results",
		"/api/campaigns/1/summary",
		"/api/campaigns/1/positions",
		"/api/campaigns/1/export.xlsx",
		"/api/campaigns/1/export.pdf",
	}
	for _, path := range paths {
		expectStatus(t, call(t, testCtx, http.MethodGet, path, testCtx.apiKey, nil), http.StatusOK)
		expectStatus(t, call(t, testCtx, http.MethodGet, path, sameOrgAdmin.ApiKey, nil), http.StatusOK)
		expectStatus(t, call(t, testCtx, http.MethodGet, path, sameOrgUser.ApiKey, nil), http.StatusOK)
		expectStatus(t, call(t, testCtx, http.MethodGet, path, otherOrgAdmin.ApiKey, nil), http.StatusNotFound)
	}

	for _, key := range []string{testCtx.apiKey, sameOrgAdmin.ApiKey} {
		for _, path := range []string{"/api/campaigns/", "/api/campaigns/1"} {
			w := call(t, testCtx, http.MethodGet, path, key, nil)
			expectStatus(t, w, http.StatusOK)
			if bytes.Contains(w.Body.Bytes(), []byte("smtp-secret")) {
				t.Fatalf("%s returned the SMTP password", path)
			}
			if !bytes.Contains(w.Body.Bytes(), []byte("Test campaign")) {
				t.Fatalf("%s did not return the campaign", path)
			}
		}
	}
	w := call(t, testCtx, http.MethodGet, "/api/campaigns/", otherOrgAdmin.ApiKey, nil)
	expectStatus(t, w, http.StatusOK)
	if bytes.Contains(w.Body.Bytes(), []byte("Test campaign")) {
		t.Fatalf("another organization's campaign was listed")
	}
}

func loginAs(t *testing.T, testCtx *testContext, lr loginRequest) (*httptest.ResponseRecorder, loginResponse) {
	t.Helper()
	w := call(t, testCtx, http.MethodPost, "/api/login", "", lr)
	resp := loginResponse{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("error decoding login response: %v (%s)", err, w.Body.String())
	}
	return w, resp
}

// An account flagged password_change_required (the bootstrap admin) only
// gets its API key once it has chosen a new password.
func TestLoginForcesPasswordChange(t *testing.T) {
	testCtx := setupTest(t)
	hash, err := auth.GeneratePasswordHash("initial-password")
	if err != nil {
		t.Fatalf("error hashing password: %v", err)
	}
	testCtx.admin.Hash = hash
	testCtx.admin.PasswordChangeRequired = true
	if err := models.PutUser(&testCtx.admin); err != nil {
		t.Fatalf("error updating admin: %v", err)
	}
	name := testCtx.admin.Username

	w, resp := loginAs(t, testCtx, loginRequest{Username: name, Password: "initial-password"})
	expectStatus(t, w, http.StatusForbidden)
	if !resp.PasswordChangeRequired || resp.ApiKey != "" || resp.User != nil {
		t.Fatalf("expected a password change demand without credentials, got %+v", resp)
	}

	// Too short, and identical to the old one.
	w, resp = loginAs(t, testCtx, loginRequest{Username: name, Password: "initial-password", NewPassword: "short"})
	expectStatus(t, w, http.StatusBadRequest)
	if resp.ApiKey != "" {
		t.Fatalf("API key returned despite a rejected new password")
	}
	w, _ = loginAs(t, testCtx, loginRequest{Username: name, Password: "initial-password", NewPassword: "initial-password"})
	expectStatus(t, w, http.StatusBadRequest)

	// A wrong current password never reaches the change step.
	w, resp = loginAs(t, testCtx, loginRequest{Username: name, Password: "wrong", NewPassword: "a-brand-new-password"})
	expectStatus(t, w, http.StatusUnauthorized)
	if resp.PasswordChangeRequired {
		t.Fatalf("a failed login revealed the account state")
	}

	w, resp = loginAs(t, testCtx, loginRequest{Username: name, Password: "initial-password", NewPassword: "a-brand-new-password"})
	expectStatus(t, w, http.StatusOK)
	if !resp.Success || resp.ApiKey != testCtx.apiKey {
		t.Fatalf("expected a successful login, got %+v", resp)
	}
	stored, err := models.GetUser(testCtx.admin.Id)
	if err != nil {
		t.Fatalf("error getting admin: %v", err)
	}
	if stored.PasswordChangeRequired {
		t.Fatalf("password_change_required was not cleared")
	}
	if err := auth.ValidatePassword("a-brand-new-password", stored.Hash); err != nil {
		t.Fatalf("the new password was not stored")
	}
}

// Password guessing against one account is throttled.
func TestLoginIsRateLimited(t *testing.T) {
	testCtx := setupTest(t)
	name := testCtx.admin.Username
	limited := false
	for i := 0; i < 10; i++ {
		w, _ := loginAs(t, testCtx, loginRequest{Username: name, Password: fmt.Sprintf("guess-%d", i)})
		if w.Code == http.StatusTooManyRequests {
			limited = true
			break
		}
		expectStatus(t, w, http.StatusUnauthorized)
	}
	if !limited {
		t.Fatalf("10 wrong passwords in a row were all accepted for checking")
	}
	// Other accounts are unaffected.
	w, _ := loginAs(t, testCtx, loginRequest{Username: "someone-else", Password: "guess"})
	expectStatus(t, w, http.StatusUnauthorized)
}

// A user cannot lift a forced password change, or lock state, on their own
// account with their API key; an admin of the organization still can.
func TestUserCannotClearOwnAccountFlags(t *testing.T) {
	testCtx := setupTest(t)
	member := createUserInOrg(t, "member", models.RoleUser, testCtx.admin.OrganizationId)
	member.PasswordChangeRequired = true
	if err := models.PutUser(&member); err != nil {
		t.Fatalf("error updating user: %v", err)
	}
	url := fmt.Sprintf("/api/users/%d", member.Id)

	clear := userRequest{Username: member.Username, Role: models.RoleUser}
	expectStatus(t, call(t, testCtx, http.MethodPut, url, member.ApiKey, clear), http.StatusBadRequest)
	lock := userRequest{Username: member.Username, Role: models.RoleUser, PasswordChangeRequired: true, AccountLocked: true}
	expectStatus(t, call(t, testCtx, http.MethodPut, url, member.ApiKey, lock), http.StatusBadRequest)
	got, err := models.GetUser(member.Id)
	if err != nil {
		t.Fatalf("error getting user: %v", err)
	}
	if !got.PasswordChangeRequired || got.AccountLocked {
		t.Fatalf("the user changed their own account flags: %+v", got)
	}

	// Unchanged flags are still a valid self-service update.
	keep := userRequest{Username: member.Username, Role: models.RoleUser, PasswordChangeRequired: true}
	expectStatus(t, call(t, testCtx, http.MethodPut, url, member.ApiKey, keep), http.StatusOK)

	// Choosing a new password is what the flag demands, so it clears it.
	change := userRequest{Username: member.Username, Role: models.RoleUser, Password: "a-new-long-password-1"}
	expectStatus(t, call(t, testCtx, http.MethodPut, url, member.ApiKey, change), http.StatusOK)
	if got, _ = models.GetUser(member.Id); got.PasswordChangeRequired {
		t.Fatal("a new password did not clear the forced password change")
	}
	// An admin of the organization can set and clear the flag at will.
	expectStatus(t, call(t, testCtx, http.MethodPut, url, testCtx.apiKey, keep), http.StatusOK)
	expectStatus(t, call(t, testCtx, http.MethodPut, url, testCtx.apiKey, clear), http.StatusOK)
}

// A locked user cannot unlock the account with the API key: the key is
// refused before the request reaches the user endpoint.
func TestLockedUserCannotUnlockWithAPIKey(t *testing.T) {
	testCtx := setupTest(t)
	member := createUserInOrg(t, "member", models.RoleUser, testCtx.admin.OrganizationId)
	member.AccountLocked = true
	if err := models.PutUser(&member); err != nil {
		t.Fatalf("error locking user: %v", err)
	}
	unlock := userRequest{Username: member.Username, Role: models.RoleUser}
	url := fmt.Sprintf("/api/users/%d", member.Id)
	expectStatus(t, call(t, testCtx, http.MethodPut, url, member.ApiKey, unlock), http.StatusUnauthorized)
	got, err := models.GetUser(member.Id)
	if err != nil {
		t.Fatalf("error getting user: %v", err)
	}
	if !got.AccountLocked {
		t.Fatal("a locked user unlocked their own account")
	}
}
