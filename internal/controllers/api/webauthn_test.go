package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hookline/hookline/internal/audit"
	"github.com/hookline/hookline/internal/auth"
	"github.com/hookline/hookline/internal/config"
	"github.com/hookline/hookline/internal/fido2"
	"github.com/hookline/hookline/internal/fido2/fido2test"
	"github.com/hookline/hookline/internal/middleware/ratelimit"
	"github.com/hookline/hookline/internal/models"
)

const (
	waRPID     = "hookline.test"
	waOrigin   = "https://hookline.test"
	waPassword = "Correct-Horse-Battery-9!"
)

var (
	waHashOnce sync.Once
	waHash     string
)

// setupWebAuthn is setupTest with security keys configured and a rate
// limiter roomy enough for a test that signs in many times.
func setupWebAuthn(t *testing.T, conf *config.WebAuthn) *testContext {
	t.Helper()
	testCtx := setupTest(t)
	if conf == nil {
		conf = &config.WebAuthn{RPID: waRPID, RPOrigins: []string{waOrigin}}
	}
	if err := fido2.Setup(conf); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = fido2.Setup(nil) })
	testCtx.apiServer = NewServer(WithLimiter(ratelimit.NewPostLimiter(ratelimit.WithRequestsPerMinute(1000))))
	return testCtx
}

// createLoginUser creates a user who can sign in with waPassword.
func createLoginUser(t *testing.T, username, slug string, orgID int64) models.User {
	t.Helper()
	waHashOnce.Do(func() {
		hash, err := auth.GeneratePasswordHash(waPassword)
		if err != nil {
			t.Fatal(err)
		}
		waHash = hash
	})
	u := createUserInOrg(t, username, slug, orgID)
	u.Hash = waHash
	if err := models.PutUser(&u); err != nil {
		t.Fatal(err)
	}
	return u
}

func passwordLogin(t *testing.T, testCtx *testContext, username, password, newPassword string) (int, loginResponse) {
	t.Helper()
	w := call(t, testCtx, http.MethodPost, "/api/login", "", loginRequest{Username: username, Password: password, NewPassword: newPassword})
	res := loginResponse{}
	decodeInto(t, w.Body.Bytes(), &res)
	return w.Code, res
}

func answerLogin(t *testing.T, testCtx *testContext, token string, credential []byte, name string) (int, loginResponse) {
	t.Helper()
	w := call(t, testCtx, http.MethodPost, "/api/login/webauthn", "", map[string]interface{}{
		"login_token": token, "name": name, "credential": json.RawMessage(credential)})
	res := loginResponse{}
	decodeInto(t, w.Body.Bytes(), &res)
	return w.Code, res
}

// beginLogin does the password step for an account that continues with a
// security key and returns the answer to it.
func beginLogin(t *testing.T, testCtx *testContext, username, mode string) loginResponse {
	t.Helper()
	code, res := passwordLogin(t, testCtx, username, waPassword, "")
	if code != http.StatusAccepted || res.LoginToken == "" || res.WebAuthn == nil || res.WebAuthn.Mode != mode {
		t.Fatalf("expected the %s step for %s, got %d %+v", mode, username, code, res)
	}
	if res.Token != "" || res.ApiKey != "" || res.User != nil {
		t.Fatalf("the password alone must not sign %s in: %+v", username, res)
	}
	return res
}

// signIn signs a user in, with the key when one is given, and returns the
// session token.
func signIn(t *testing.T, testCtx *testContext, username string, key *fido2test.Key) string {
	t.Helper()
	if key == nil {
		code, res := passwordLogin(t, testCtx, username, waPassword, "")
		if code != http.StatusOK || res.Token == "" {
			t.Fatalf("password login of %s failed: %d %+v", username, code, res)
		}
		return res.Token
	}
	step := beginLogin(t, testCtx, username, fido2.KindLogin)
	assertion, err := key.Get(step.WebAuthn.Options)
	if err != nil {
		t.Fatal(err)
	}
	code, res := answerLogin(t, testCtx, step.LoginToken, assertion, "")
	if code != http.StatusOK || res.Token == "" {
		t.Fatalf("security key login of %s failed: %d %+v", username, code, res)
	}
	return res.Token
}

// registerKey adds a key to the account of a session.
func registerKey(t *testing.T, testCtx *testContext, session, name string) *fido2test.Key {
	t.Helper()
	w := call(t, testCtx, http.MethodPost, "/api/webauthn/register/begin", session, nil)
	expectStatus(t, w, http.StatusOK)
	begin := struct {
		RegistrationToken string      `json:"registration_token"`
		Options           interface{} `json:"options"`
	}{}
	decodeInto(t, w.Body.Bytes(), &begin)
	key := fido2test.NewKey(waRPID, waOrigin)
	credential, err := key.Create(begin.Options)
	if err != nil {
		t.Fatal(err)
	}
	w = call(t, testCtx, http.MethodPost, "/api/webauthn/register/finish", session, map[string]interface{}{
		"registration_token": begin.RegistrationToken, "name": name, "credential": json.RawMessage(credential)})
	expectStatus(t, w, http.StatusCreated)
	return key
}

func listKeys(t *testing.T, testCtx *testContext, session string) webAuthnOverview {
	t.Helper()
	w := call(t, testCtx, http.MethodGet, "/api/webauthn/credentials", session, nil)
	expectStatus(t, w, http.StatusOK)
	overview := webAuthnOverview{}
	decodeInto(t, w.Body.Bytes(), &overview)
	return overview
}

func setPolicy(t *testing.T, testCtx *testContext, key string, requireFIDO2, apiKeysDisabled bool) {
	t.Helper()
	w := call(t, testCtx, http.MethodPut, "/api/organizations/me/security", key,
		map[string]bool{"require_fido2": requireFIDO2, "api_keys_disabled": apiKeysDisabled})
	expectStatus(t, w, http.StatusOK)
}

// A login without a security key gets a session token that works like an
// API key until it is signed out or expires.
func TestSessionLogin(t *testing.T) {
	testCtx := setupWebAuthn(t, nil)
	events := captureAudit(t)
	u := createLoginUser(t, "sam", models.RoleUser, 1)

	code, res := passwordLogin(t, testCtx, "sam", waPassword, "")
	if code != http.StatusOK || res.Token == "" || res.Token == u.ApiKey || res.ApiKey != u.ApiKey || res.ExpiresDate == nil {
		t.Fatalf("unexpected login answer: %d %+v", code, res)
	}
	if left := time.Until(*res.ExpiresDate); left <= 0 || left > models.SessionLifetime {
		t.Fatalf("unexpected session lifetime: %s", left)
	}
	if e := findEvent(events(), audit.EventLoginSuccess); e == nil || e.Details["method"] != "password" {
		t.Fatalf("expected a password login in the audit log: %+v", e)
	}
	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/campaigns/", res.Token, nil), http.StatusOK)

	// A second session of the same user is independent of the first.
	other := signIn(t, testCtx, "sam", nil)
	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/logout", res.Token, nil), http.StatusOK)
	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/campaigns/", res.Token, nil), http.StatusUnauthorized)
	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/campaigns/", other, nil), http.StatusOK)
	if findEvent(events(), audit.EventLogout) == nil {
		t.Fatal("the logout is missing in the audit log")
	}

	if err := models.ExpireSessionForTesting(other); err != nil {
		t.Fatal(err)
	}
	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/campaigns/", other, nil), http.StatusUnauthorized)

	// Locking the account cuts off its sessions, and a password set by an
	// administrator ends them.
	session := signIn(t, testCtx, "sam", nil)
	w := call(t, testCtx, http.MethodPut, fmt.Sprintf("/api/users/%d", u.Id), testCtx.apiKey,
		userRequest{Username: "sam", Role: models.RoleUser, Password: "Another-Passw0rd-For-Sam!"})
	expectStatus(t, w, http.StatusOK)
	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/campaigns/", session, nil), http.StatusUnauthorized)
}

// The whole way of an account that chooses to use a key: register it in
// the settings, then sign in with password and key.
func TestSecurityKeyLogin(t *testing.T) {
	testCtx := setupWebAuthn(t, nil)
	events := captureAudit(t)
	u := createLoginUser(t, "kim", models.RoleUser, 1)
	session := signIn(t, testCtx, "kim", nil)

	if o := listKeys(t, testCtx, session); !o.Configured || o.RPID != waRPID || o.Required || len(o.Credentials) != 0 {
		t.Fatalf("unexpected overview: %+v", o)
	}
	key := registerKey(t, testCtx, session, "  Blue YubiKey ")
	overview := listKeys(t, testCtx, session)
	if len(overview.Credentials) != 1 || overview.Credentials[0].Name != "Blue YubiKey" || overview.Required {
		t.Fatalf("unexpected keys: %+v", overview)
	}
	if e := findEvent(events(), audit.EventWebAuthnRegistered); e == nil || e.Target.ID != u.Id || e.OrganizationID != 1 {
		t.Fatalf("the registration is missing in the audit log: %+v", e)
	}
	// Nothing of the key material is handed out.
	raw := call(t, testCtx, http.MethodGet, "/api/webauthn/credentials", session, nil).Body.String()
	for _, secret := range []string{key.CredentialID(), "public_key", "sign_count"} {
		if strings.Contains(raw, secret) {
			t.Fatalf("the key list contains %q: %s", secret, raw)
		}
	}

	// From now on the password alone is not enough.
	step := beginLogin(t, testCtx, "kim", fido2.KindLogin)
	// Another key does not get in, and the attempt uses the token up.
	stranger, err := fido2test.NewKey(waRPID, waOrigin).Get(step.WebAuthn.Options)
	if err != nil {
		t.Fatal(err)
	}
	if code, res := answerLogin(t, testCtx, step.LoginToken, stranger, ""); code != http.StatusUnauthorized || res.Token != "" {
		t.Fatalf("a foreign key was accepted: %d %+v", code, res)
	}
	good, _ := key.Get(step.WebAuthn.Options)
	if code, _ := answerLogin(t, testCtx, step.LoginToken, good, ""); code != http.StatusUnauthorized {
		t.Fatalf("a used login token was accepted: %d", code)
	}
	if e := findEvent(events(), audit.EventLoginFailure); e == nil {
		t.Fatal("the failed second step is missing in the audit log")
	}

	token := signIn(t, testCtx, "kim", key)
	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/campaigns/", token, nil), http.StatusOK)
	var success *audit.Event
	for _, e := range events() {
		if e.Event == audit.EventLoginSuccess && e.Details["method"] == "webauthn" {
			e := e
			success = &e
		}
	}
	if success == nil || success.Actor.Username != "kim" {
		t.Fatalf("the security key login is missing in the audit log: %+v", success)
	}
	stored, _ := models.GetWebAuthnCredentials(u.Id)
	if len(stored) != 1 || stored[0].SignCount == 0 || stored[0].LastUsedDate.IsZero() {
		t.Fatalf("the use of the key was not recorded: %+v", stored)
	}

	// Rename and delete. Without a policy the last key may go.
	id := overview.Credentials[0].Id
	w := call(t, testCtx, http.MethodPut, fmt.Sprintf("/api/webauthn/credentials/%d", id), token, map[string]string{"name": "Desk key"})
	expectStatus(t, w, http.StatusOK)
	if got := listKeys(t, testCtx, token).Credentials[0].Name; got != "Desk key" {
		t.Fatalf("the key was not renamed: %q", got)
	}
	expectStatus(t, call(t, testCtx, http.MethodDelete, fmt.Sprintf("/api/webauthn/credentials/%d", id), token, nil), http.StatusOK)
	if findEvent(events(), audit.EventWebAuthnRenamed) == nil || findEvent(events(), audit.EventWebAuthnDeleted) == nil {
		t.Fatal("rename or delete is missing in the audit log")
	}
	signIn(t, testCtx, "kim", nil)
}

// A challenge works once and only for a few minutes.
func TestLoginChallengeExpiresAndIsSingleUse(t *testing.T) {
	testCtx := setupWebAuthn(t, nil)
	createLoginUser(t, "lee", models.RoleUser, 1)
	key := registerKey(t, testCtx, signIn(t, testCtx, "lee", nil), "key")

	// Reused: the first answer signs in, the same answer again does not.
	step := beginLogin(t, testCtx, "lee", fido2.KindLogin)
	assertion, _ := key.Get(step.WebAuthn.Options)
	if code, _ := answerLogin(t, testCtx, step.LoginToken, assertion, ""); code != http.StatusOK {
		t.Fatalf("login failed: %d", code)
	}
	if code, res := answerLogin(t, testCtx, step.LoginToken, assertion, ""); code != http.StatusUnauthorized || res.Token != "" {
		t.Fatalf("a replayed answer was accepted: %d %+v", code, res)
	}

	// Expired.
	step = beginLogin(t, testCtx, "lee", fido2.KindLogin)
	assertion, _ = key.Get(step.WebAuthn.Options)
	testCtx.apiServer.ceremonies.SetClockForTesting(func() time.Time { return time.Now().Add(fido2.CeremonyLifetime + time.Second) })
	if code, res := answerLogin(t, testCtx, step.LoginToken, assertion, ""); code != http.StatusUnauthorized || res.Token != "" {
		t.Fatalf("an expired challenge was accepted: %d %+v", code, res)
	}
	testCtx.apiServer.ceremonies.SetClockForTesting(time.Now)

	// An answer to an older challenge does not fit a newer login token.
	first := beginLogin(t, testCtx, "lee", fido2.KindLogin)
	second := beginLogin(t, testCtx, "lee", fido2.KindLogin)
	old, _ := key.Get(first.WebAuthn.Options)
	if code, _ := answerLogin(t, testCtx, second.LoginToken, old, ""); code != http.StatusUnauthorized {
		t.Fatalf("an answer to another challenge was accepted: %d", code)
	}

	// The token of a login cannot be used to add a key, and the other way
	// round.
	session := signIn(t, testCtx, "lee", key)
	loginStep := beginLogin(t, testCtx, "lee", fido2.KindLogin)
	credential, _ := fido2test.NewKey(waRPID, waOrigin).Create(loginStep.WebAuthn.Options)
	w := call(t, testCtx, http.MethodPost, "/api/webauthn/register/finish", session, map[string]interface{}{
		"registration_token": loginStep.LoginToken, "credential": json.RawMessage(credential)})
	expectStatus(t, w, http.StatusBadRequest)
	if n, _ := models.CountWebAuthnCredentials(1); n != 0 {
		t.Fatal("unexpected key on the admin account")
	}
}

// The second step is rate limited like the first.
func TestSecondStepIsRateLimited(t *testing.T) {
	testCtx := setupWebAuthn(t, nil)
	testCtx.apiServer = NewServer() // the default limit
	events := captureAudit(t)
	limited := false
	for i := 0; i < ratelimit.DefaultRequestsPerMinute+2; i++ {
		code, _ := answerLogin(t, testCtx, "guessed-token", []byte(`{"id":"x"}`), "")
		if code == http.StatusTooManyRequests {
			limited = true
			break
		}
		if code != http.StatusUnauthorized {
			t.Fatalf("unexpected status %d", code)
		}
	}
	if !limited {
		t.Fatal("guessing login tokens was never rate limited")
	}
	var reasons []string
	for _, e := range events() {
		reasons = append(reasons, e.Reason)
	}
	if len(reasons) == 0 || reasons[0] != audit.ReasonWebAuthnChallenge || reasons[len(reasons)-1] != audit.ReasonRateLimited {
		t.Fatalf("unexpected audit reasons: %v", reasons)
	}
}

// A key whose signature counter does not move forward is refused, and the
// refusal is written to the audit log.
func TestCloneDetection(t *testing.T) {
	testCtx := setupWebAuthn(t, nil)
	events := captureAudit(t)
	u := createLoginUser(t, "max", models.RoleUser, 1)
	key := registerKey(t, testCtx, signIn(t, testCtx, "max", nil), "original")
	signIn(t, testCtx, "max", key)
	signIn(t, testCtx, "max", key)

	// The copy still has the counter of the day it was made.
	key.SignCount = 0
	step := beginLogin(t, testCtx, "max", fido2.KindLogin)
	assertion, _ := key.Get(step.WebAuthn.Options)
	code, res := answerLogin(t, testCtx, step.LoginToken, assertion, "")
	if code != http.StatusUnauthorized || res.Token != "" {
		t.Fatalf("a cloned key was accepted: %d %+v", code, res)
	}
	e := findEvent(events(), audit.EventWebAuthnCloneDetected)
	if e == nil || e.Outcome != audit.OutcomeFailure || e.Target.ID != u.Id || e.Details["credential"] != "original" {
		t.Fatalf("the clone is missing in the audit log: %+v", e)
	}
	// The stored counter did not go back.
	if stored, _ := models.GetWebAuthnCredentials(u.Id); stored[0].SignCount != 2 {
		t.Fatalf("unexpected counter: %d", stored[0].SignCount)
	}
}

// An organization that requires a key: the first login registers one, the
// last key cannot be deleted, other organizations are not affected.
func TestOrganizationRequiresSecurityKey(t *testing.T) {
	testCtx := setupWebAuthn(t, nil)
	events := captureAudit(t)
	strict := createOrg(t, "Strict GmbH")
	relaxed := createOrg(t, "Relaxed AG")
	admin := createLoginUser(t, "strict-admin", models.RoleAdmin, strict.Id)
	member := createLoginUser(t, "strict-user", models.RoleUser, strict.Id)
	createLoginUser(t, "strict-auditor", models.RoleAuditor, strict.Id)
	outsider := createLoginUser(t, "relaxed-admin", models.RoleAdmin, relaxed.Id)

	// Only an Org Admin sets the policy, and only for their own organization.
	expectStatus(t, call(t, testCtx, http.MethodPut, "/api/organizations/me/security", member.ApiKey, map[string]bool{"require_fido2": true}), http.StatusForbidden)
	setPolicy(t, testCtx, admin.ApiKey, true, false)
	if e := findEvent(events(), audit.EventOrganizationSecurityChanged); e == nil || e.OrganizationID != strict.Id || e.Details["require_fido2"] != true {
		t.Fatalf("the policy change is missing in the audit log: %+v", e)
	}
	if o, _ := models.GetOrganization(relaxed.Id); o.RequireFIDO2 {
		t.Fatal("the policy leaked into another organization")
	}
	// An Org Admin naming another organization is refused, not obeyed.
	w := callIn(t, testCtx, strict.Id, http.MethodPut, "/api/organizations/me/security", outsider.ApiKey, map[string]bool{"require_fido2": false})
	if w.Code == http.StatusOK {
		t.Fatal("an Org Admin changed the policy of another organization")
	}
	if o, _ := models.GetOrganization(strict.Id); !o.RequireFIDO2 {
		t.Fatal("the policy of the organization was changed from outside")
	}
	signIn(t, testCtx, "relaxed-admin", nil)

	// First login: register a key on the spot.
	step := beginLogin(t, testCtx, "strict-user", fido2.KindLoginRegistration)
	key := fido2test.NewKey(waRPID, waOrigin)
	credential, err := key.Create(step.WebAuthn.Options)
	if err != nil {
		t.Fatal(err)
	}
	code, res := answerLogin(t, testCtx, step.LoginToken, credential, "First key")
	if code != http.StatusOK || res.Token == "" || res.User == nil || res.User.SecurityKeys != 1 {
		t.Fatalf("the forced registration failed: %d %+v", code, res)
	}
	session := res.Token
	overview := listKeys(t, testCtx, session)
	if !overview.Required || len(overview.Credentials) != 1 || overview.Credentials[0].Name != "First key" {
		t.Fatalf("unexpected overview: %+v", overview)
	}
	// The same registration answer cannot be used for the next login.
	again := beginLogin(t, testCtx, "strict-user", fido2.KindLogin)
	if code, _ := answerLogin(t, testCtx, again.LoginToken, credential, ""); code != http.StatusUnauthorized {
		t.Fatalf("a registration answer signed in: %d", code)
	}

	// The last key stays; with a second one, either may go.
	first := overview.Credentials[0].Id
	expectStatus(t, call(t, testCtx, http.MethodDelete, fmt.Sprintf("/api/webauthn/credentials/%d", first), session, nil), http.StatusConflict)
	backup := registerKey(t, testCtx, session, "Backup key")
	expectStatus(t, call(t, testCtx, http.MethodDelete, fmt.Sprintf("/api/webauthn/credentials/%d", first), session, nil), http.StatusOK)
	signIn(t, testCtx, "strict-user", backup)

	// A read-only account must be able to register its key as well.
	step = beginLogin(t, testCtx, "strict-auditor", fido2.KindLoginRegistration)
	auditorKey := fido2test.NewKey(waRPID, waOrigin)
	credential, _ = auditorKey.Create(step.WebAuthn.Options)
	code, res = answerLogin(t, testCtx, step.LoginToken, credential, "")
	if code != http.StatusOK {
		t.Fatalf("the auditor could not register a key: %d %+v", code, res)
	}
	registerKey(t, testCtx, res.Token, "second")
	if keys := listKeys(t, testCtx, res.Token).Credentials; len(keys) != 2 || keys[0].Name != models.DefaultWebAuthnCredentialName {
		t.Fatalf("unexpected auditor keys: %+v", keys)
	}

	// A user's keys are their own: another account cannot see, rename or
	// delete them.
	adminStep := beginLogin(t, testCtx, "strict-admin", fido2.KindLoginRegistration)
	credential, _ = fido2test.NewKey(waRPID, waOrigin).Create(adminStep.WebAuthn.Options)
	_, adminRes := answerLogin(t, testCtx, adminStep.LoginToken, credential, "admin key")
	memberKeys := listKeys(t, testCtx, session).Credentials
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		w := call(t, testCtx, method, fmt.Sprintf("/api/webauthn/credentials/%d", memberKeys[0].Id), adminRes.Token, map[string]string{"name": "x"})
		expectStatus(t, w, http.StatusNotFound)
	}
	if keys := listKeys(t, testCtx, adminRes.Token).Credentials; len(keys) != 1 || keys[0].Name != "admin key" {
		t.Fatalf("unexpected keys of the admin: %+v", keys)
	}
}

// Without a webauthn configuration the policy cannot be switched on, and
// an account that needs a key is refused instead of let in.
func TestSecurityKeysNotConfigured(t *testing.T) {
	testCtx := setupWebAuthn(t, nil)
	org := createOrg(t, "Tenant")
	admin := createLoginUser(t, "tenant-admin", models.RoleAdmin, org.Id)
	createLoginUser(t, "tenant-user", models.RoleUser, org.Id)
	registerKey(t, testCtx, signIn(t, testCtx, "tenant-user", nil), "key")

	if err := fido2.Setup(nil); err != nil {
		t.Fatal(err)
	}
	w := call(t, testCtx, http.MethodPut, "/api/organizations/me/security", admin.ApiKey, map[string]bool{"require_fido2": true})
	expectStatus(t, w, http.StatusBadRequest)
	if o, _ := models.GetOrganization(org.Id); o.RequireFIDO2 {
		t.Fatal("the policy was switched on although no key can be registered")
	}
	// Has a key: no way in with the password alone.
	if code, res := passwordLogin(t, testCtx, "tenant-user", waPassword, ""); code != http.StatusServiceUnavailable || res.Token != "" || res.ApiKey != "" {
		t.Fatalf("expected the login to be refused: %d %+v", code, res)
	}
	session := signIn(t, testCtx, "tenant-admin", nil)
	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/webauthn/register/begin", session, nil), http.StatusServiceUnavailable)
	if listKeys(t, testCtx, session).Configured {
		t.Fatal("reported as configured")
	}
	// Switching API keys off needs no security keys.
	setPolicy(t, testCtx, admin.ApiKey, false, true)
}

// Org Admins reset the keys of users in their own organization, a Super
// Admin of everybody; nobody reaches into another organization.
func TestSecurityKeyReset(t *testing.T) {
	testCtx := setupWebAuthn(t, nil)
	events := captureAudit(t)
	orgA := createOrg(t, "Org A")
	orgB := createOrg(t, "Org B")
	adminA := createLoginUser(t, "admin-a", models.RoleAdmin, orgA.Id)
	userA := createLoginUser(t, "user-a", models.RoleUser, orgA.Id)
	adminB := createLoginUser(t, "admin-b", models.RoleAdmin, orgB.Id)
	plainB := createLoginUser(t, "user-b", models.RoleUser, orgB.Id)
	setPolicy(t, testCtx, adminA.ApiKey, true, false)

	step := beginLogin(t, testCtx, "user-a", fido2.KindLoginRegistration)
	key := fido2test.NewKey(waRPID, waOrigin)
	credential, _ := key.Create(step.WebAuthn.Options)
	_, res := answerLogin(t, testCtx, step.LoginToken, credential, "lost key")
	session := res.Token
	path := fmt.Sprintf("/api/users/%d/webauthn", userA.Id)

	// The other organization: neither its admin nor its users, and the
	// answer does not tell whether the user exists.
	expectStatus(t, call(t, testCtx, http.MethodDelete, path, adminB.ApiKey, nil), http.StatusNotFound)
	expectStatus(t, callIn(t, testCtx, orgA.Id, http.MethodDelete, path, adminB.ApiKey, nil), http.StatusForbidden)
	expectStatus(t, call(t, testCtx, http.MethodDelete, path, plainB.ApiKey, nil), http.StatusForbidden)
	// The user themselves has no reset, and an Org Admin none for a Super Admin.
	expectStatus(t, call(t, testCtx, http.MethodDelete, path, userA.ApiKey, nil), http.StatusForbidden)
	adminDefault := createLoginUser(t, "default-admin", models.RoleAdmin, 1)
	expectStatus(t, call(t, testCtx, http.MethodDelete, fmt.Sprintf("/api/users/%d/webauthn", testCtx.admin.Id), adminDefault.ApiKey, nil), http.StatusForbidden)
	if n, _ := models.CountWebAuthnCredentials(userA.Id); n != 1 {
		t.Fatalf("a refused reset removed keys: %d left", n)
	}
	if findEvent(events(), audit.EventWebAuthnReset) != nil {
		t.Fatal("a refused reset was logged as done")
	}

	// The list of users shows who has keys, per organization.
	w := call(t, testCtx, http.MethodGet, "/api/users/", adminA.ApiKey, nil)
	listed := []models.User{}
	decodeInto(t, w.Body.Bytes(), &listed)
	if len(listed) != 2 {
		t.Fatalf("expected the two users of the organization, got %d", len(listed))
	}
	for _, l := range listed {
		if want := map[int64]int{userA.Id: 1}[l.Id]; l.SecurityKeys != want {
			t.Fatalf("%s: expected %d keys, got %d", l.Username, want, l.SecurityKeys)
		}
	}

	// Their own admin can. The keys and the sessions are gone, and the
	// next login registers a new key.
	expectStatus(t, call(t, testCtx, http.MethodDelete, path, adminA.ApiKey, nil), http.StatusOK)
	e := findEvent(events(), audit.EventWebAuthnReset)
	if e == nil || e.Actor.Username != "admin-a" || e.Target.ID != userA.Id || e.OrganizationID != orgA.Id || e.Details["credentials_removed"] != float64(1) {
		t.Fatalf("the reset is missing in the audit log: %+v", e)
	}
	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/campaigns/", session, nil), http.StatusUnauthorized)
	step = beginLogin(t, testCtx, "user-a", fido2.KindLoginRegistration)
	// The lost key does not come back by itself.
	old, _ := key.Get(step.WebAuthn.Options)
	if code, _ := answerLogin(t, testCtx, step.LoginToken, old, ""); code != http.StatusUnauthorized {
		t.Fatalf("a reset key signed in: %d", code)
	}

	// A Super Admin resets keys in any organization.
	registerKey(t, testCtx, signIn(t, testCtx, "user-b", nil), "key b")
	expectStatus(t, call(t, testCtx, http.MethodDelete, fmt.Sprintf("/api/users/%d/webauthn", plainB.Id), testCtx.apiKey, nil), http.StatusOK)
	if n, _ := models.CountWebAuthnCredentials(plainB.Id); n != 0 {
		t.Fatalf("the Super Admin reset left %d keys", n)
	}
	signIn(t, testCtx, "user-b", nil)
}

// A forced password change is only stored once the security key has
// answered: the temporary password alone changes nothing.
func TestPasswordChangeWaitsForSecurityKey(t *testing.T) {
	testCtx := setupWebAuthn(t, nil)
	u := createLoginUser(t, "new-hire", models.RoleUser, 1)
	key := registerKey(t, testCtx, signIn(t, testCtx, "new-hire", nil), "key")
	u, _ = models.GetUser(u.Id)
	u.PasswordChangeRequired = true
	if err := models.PutUser(&u); err != nil {
		t.Fatal(err)
	}
	const next = "A-Brand-New-Passw0rd!"

	if code, res := passwordLogin(t, testCtx, "new-hire", waPassword, ""); code != http.StatusForbidden || !res.PasswordChangeRequired {
		t.Fatalf("expected the password change to be demanded: %d %+v", code, res)
	}
	code, step := passwordLogin(t, testCtx, "new-hire", waPassword, next)
	if code != http.StatusAccepted || step.WebAuthn == nil || step.WebAuthn.Mode != fido2.KindLogin {
		t.Fatalf("expected the security key step: %d %+v", code, step)
	}
	if stored, _ := models.GetUser(u.Id); auth.ValidatePassword(waPassword, stored.Hash) != nil || !stored.PasswordChangeRequired {
		t.Fatal("the password was changed before the security key answered")
	}
	assertion, _ := key.Get(step.WebAuthn.Options)
	if code, res := answerLogin(t, testCtx, step.LoginToken, assertion, ""); code != http.StatusOK || res.Token == "" {
		t.Fatalf("login failed: %d %+v", code, res)
	}
	stored, _ := models.GetUser(u.Id)
	if auth.ValidatePassword(next, stored.Hash) != nil || stored.PasswordChangeRequired {
		t.Fatal("the new password was not stored after the second step")
	}
}

// API keys keep working without a security key unless the organization
// switches them off. Sessions always work. Keys are managed from a
// session only.
func TestAPIKeyPolicy(t *testing.T) {
	testCtx := setupWebAuthn(t, nil)
	events := captureAudit(t)
	orgA := createOrg(t, "Org A")
	orgB := createOrg(t, "Org B")
	adminA := createLoginUser(t, "admin-a", models.RoleAdmin, orgA.Id)
	userA := createLoginUser(t, "user-a", models.RoleUser, orgA.Id)
	userB := createLoginUser(t, "user-b", models.RoleUser, orgB.Id)

	// With a key registered, and even with the key required, the API key
	// still works: that is documented behaviour.
	session := signIn(t, testCtx, "user-a", nil)
	key := registerKey(t, testCtx, session, "key")
	setPolicy(t, testCtx, adminA.ApiKey, true, false)
	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/campaigns/", userA.ApiKey, nil), http.StatusOK)

	// But an API key cannot add, rename or remove security keys.
	id := listKeys(t, testCtx, session).Credentials[0].Id
	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/webauthn/credentials", userA.ApiKey, nil), http.StatusOK)
	expectStatus(t, call(t, testCtx, http.MethodPost, "/api/webauthn/register/begin", userA.ApiKey, nil), http.StatusForbidden)
	expectStatus(t, call(t, testCtx, http.MethodPut, fmt.Sprintf("/api/webauthn/credentials/%d", id), userA.ApiKey, map[string]string{"name": "x"}), http.StatusForbidden)
	expectStatus(t, call(t, testCtx, http.MethodDelete, fmt.Sprintf("/api/webauthn/credentials/%d", id), userA.ApiKey, nil), http.StatusForbidden)

	// Switched off for organization A only.
	setPolicy(t, testCtx, adminA.ApiKey, true, true)
	if e := events(); e[len(e)-1].Event != audit.EventOrganizationSecurityChanged || e[len(e)-1].Details["api_keys_disabled"] != true {
		t.Fatalf("the policy change is missing in the audit log: %+v", e[len(e)-1])
	}
	for _, apiKey := range []string{userA.ApiKey, adminA.ApiKey} {
		expectStatus(t, call(t, testCtx, http.MethodGet, "/api/campaigns/", apiKey, nil), http.StatusForbidden)
		r := call(t, testCtx, http.MethodGet, "/api/campaigns/?api_key="+apiKey, "", nil)
		expectStatus(t, r, http.StatusForbidden)
	}
	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/campaigns/", userB.ApiKey, nil), http.StatusOK)

	// The web interface is not affected, and the login no longer hands
	// the API key out.
	step := beginLogin(t, testCtx, "user-a", fido2.KindLogin)
	assertion, _ := key.Get(step.WebAuthn.Options)
	code, res := answerLogin(t, testCtx, step.LoginToken, assertion, "")
	if code != http.StatusOK || res.Token == "" || res.ApiKey != "" || res.User.ApiKey != "" {
		t.Fatalf("unexpected login answer: %d %+v", code, res)
	}
	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/campaigns/", res.Token, nil), http.StatusOK)

	// The admin switches them on again from a session.
	adminStep := beginLogin(t, testCtx, "admin-a", fido2.KindLoginRegistration)
	credential, _ := fido2test.NewKey(waRPID, waOrigin).Create(adminStep.WebAuthn.Options)
	_, adminRes := answerLogin(t, testCtx, adminStep.LoginToken, credential, "")
	setPolicy(t, testCtx, adminRes.Token, true, false)
	expectStatus(t, call(t, testCtx, http.MethodGet, "/api/campaigns/", userA.ApiKey, nil), http.StatusOK)
}

// webauthn.required_for_super_admin: unset, a Super Admin's key becomes
// mandatory once registered; true, the next login registers one.
func TestSuperAdminPolicy(t *testing.T) {
	testCtx := setupWebAuthn(t, nil)
	hash, err := auth.GeneratePasswordHash(waPassword)
	if err != nil {
		t.Fatal(err)
	}
	testCtx.admin.Hash = hash
	testCtx.admin.PasswordChangeRequired = false
	if err := models.PutUser(&testCtx.admin); err != nil {
		t.Fatal(err)
	}
	name := testCtx.admin.Username

	// Unset and no key: the password is enough, nothing is required.
	session := signIn(t, testCtx, name, nil)
	if listKeys(t, testCtx, session).Required {
		t.Fatal("a key was required of a Super Admin who has none")
	}
	// With a key it cannot be given up again.
	key := registerKey(t, testCtx, session, "admin key")
	overview := listKeys(t, testCtx, session)
	if !overview.Required {
		t.Fatal("expected the key of a Super Admin to be required once registered")
	}
	expectStatus(t, call(t, testCtx, http.MethodDelete, fmt.Sprintf("/api/webauthn/credentials/%d", overview.Credentials[0].Id), session, nil), http.StatusConflict)
	signIn(t, testCtx, name, key)

	// Explicitly optional: the last key may go.
	no := false
	if err := fido2.Setup(&config.WebAuthn{RPID: waRPID, RPOrigins: []string{waOrigin}, RequiredForSuperAdmin: &no}); err != nil {
		t.Fatal(err)
	}
	expectStatus(t, call(t, testCtx, http.MethodDelete, fmt.Sprintf("/api/webauthn/credentials/%d", overview.Credentials[0].Id), session, nil), http.StatusOK)
	signIn(t, testCtx, name, nil)

	// Required: registration at the next login. An Org Admin of the same
	// organization is not concerned.
	yes := true
	if err := fido2.Setup(&config.WebAuthn{RPID: waRPID, RPOrigins: []string{waOrigin}, RequiredForSuperAdmin: &yes}); err != nil {
		t.Fatal(err)
	}
	beginLogin(t, testCtx, name, fido2.KindLoginRegistration)
	createLoginUser(t, "org-admin", models.RoleAdmin, 1)
	signIn(t, testCtx, "org-admin", nil)
}
