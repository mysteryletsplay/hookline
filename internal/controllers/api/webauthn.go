package api

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"github.com/hookline/hookline/internal/audit"
	ctx "github.com/hookline/hookline/internal/context"
	"github.com/hookline/hookline/internal/fido2"
	log "github.com/hookline/hookline/internal/logger"
	mid "github.com/hookline/hookline/internal/middleware"
	"github.com/hookline/hookline/internal/models"
)

// maxWebAuthnBody bounds the answer of a browser to a challenge.
const maxWebAuthnBody = 1 << 20

// webAuthnAnswer is what the browser sends back for a challenge: the token
// of the ceremony, the credential the authenticator produced and, when a
// key is registered, the name the user gave it.
type webAuthnAnswer struct {
	LoginToken        string          `json:"login_token"`
	RegistrationToken string          `json:"registration_token"`
	Name              string          `json:"name"`
	Credential        json.RawMessage `json:"credential"`
}

func readWebAuthnAnswer(r *http.Request) (*webAuthnAnswer, error) {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxWebAuthnBody+1))
	if err != nil || len(body) > maxWebAuthnBody {
		return nil, errors.New("Invalid request")
	}
	a := &webAuthnAnswer{}
	if err := json.Unmarshal(body, a); err != nil || len(a.Credential) == 0 {
		return nil, errors.New("Invalid request")
	}
	return a, nil
}

// LoginWebAuthn (/api/login/webauthn) is the second step of a login. The
// first step (Login) checked the password and answered with a login_token
// and a challenge; this one takes the answer of the security key.
//
// The token works once and for a few minutes. Whatever goes wrong here,
// the login starts again with the password. Attempts are rate limited per
// user, and requests with an unknown token per remote address.
func (as *Server) LoginWebAuthn(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	if r.Method == "OPTIONS" {
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept")
		return
	}
	clientIP, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		clientIP = r.RemoteAddr
	}
	failed := func(reason string, u *models.User) {
		e := audit.Event{Event: audit.EventLoginFailure, Outcome: audit.OutcomeFailure, Reason: reason, SourceIP: clientIP}
		if u != nil {
			e.Actor, e.OrganizationID = auditActor(*u), u.OrganizationId
		}
		audit.Record(e)
	}
	restart := "Sign in again with your password."
	answer, err := readWebAuthnAnswer(r)
	if err != nil {
		JSONResponse(w, loginResponse{Success: false, Message: err.Error()}, http.StatusBadRequest)
		return
	}
	ceremony, ok := as.ceremonies.Take(answer.LoginToken)
	if !ok || (ceremony.Kind != fido2.KindLogin && ceremony.Kind != fido2.KindLoginRegistration) {
		if !as.limiter.Allow(clientIP + "|webauthn") {
			failed(audit.ReasonRateLimited, nil)
			JSONResponse(w, loginResponse{Success: false, Message: "Too many login attempts. Try again in a minute."}, http.StatusTooManyRequests)
			return
		}
		failed(audit.ReasonWebAuthnChallenge, nil)
		JSONResponse(w, loginResponse{Success: false, Message: "The sign-in has expired or was already used. " + restart}, http.StatusUnauthorized)
		return
	}
	u, err := models.GetUser(ceremony.UserID)
	if err != nil {
		failed(audit.ReasonUnknownUser, nil)
		JSONResponse(w, loginResponse{Success: false, Message: "Invalid username or password"}, http.StatusUnauthorized)
		return
	}
	if !as.limiter.Allow(clientIP + "|webauthn|" + strings.ToLower(u.Username)) {
		failed(audit.ReasonRateLimited, &u)
		JSONResponse(w, loginResponse{Success: false, Message: "Too many login attempts. Try again in a minute."}, http.StatusTooManyRequests)
		return
	}
	if u.AccountLocked {
		failed(audit.ReasonAccountLocked, &u)
		JSONResponse(w, loginResponse{Success: false, Message: "Account locked"}, http.StatusForbidden)
		return
	}
	credentials, err := models.GetWebAuthnCredentials(u.Id)
	if err != nil {
		log.Error(err)
		JSONResponse(w, loginResponse{Success: false, Message: "Error completing the login"}, http.StatusInternalServerError)
		return
	}
	if ceremony.Kind == fido2.KindLoginRegistration {
		// Only an account without a key registers one with the password
		// alone. If a key appeared since the first step, it has to be used.
		if len(credentials) > 0 {
			failed(audit.ReasonWebAuthnChallenge, &u)
			JSONResponse(w, loginResponse{Success: false, Message: "This account has a security key now. " + restart}, http.StatusUnauthorized)
			return
		}
		credential, err := fido2.FinishRegistration(u, credentials, ceremony.Session, answer.Credential)
		if err == nil {
			credential.Name = answer.Name
			err = models.PostWebAuthnCredential(&credential)
		}
		if err != nil {
			log.Warnf("security key registration of %s failed: %s", u.Username, fido2.Detail(err))
			failed(audit.ReasonWebAuthnFailed, &u)
			JSONResponse(w, loginResponse{Success: false, Message: "The security key could not be registered. " + restart}, http.StatusUnauthorized)
			return
		}
		audit.Record(audit.Event{Event: audit.EventWebAuthnRegistered, Outcome: audit.OutcomeSuccess, OrganizationID: u.OrganizationId,
			Actor: auditActor(u), Target: userTarget(u), SourceIP: clientIP,
			Details: map[string]any{"credential": credential.Name, "credential_id": credential.Id, "at_login": true}})
		as.completeLogin(w, u, ceremony.NewPasswordHash, clientIP, "webauthn_registration")
		return
	}
	credential, err := fido2.FinishLogin(u, credentials, ceremony.Session, answer.Credential)
	if errors.Is(err, fido2.ErrCloneDetected) {
		log.Warnf("login of %s refused: the signature counter of security key %q did not move forward", u.Username, credential.Name)
		audit.Record(audit.Event{Event: audit.EventWebAuthnCloneDetected, Outcome: audit.OutcomeFailure, OrganizationID: u.OrganizationId,
			Actor: auditActor(u), Target: userTarget(u), SourceIP: clientIP,
			Details: map[string]any{"credential": credential.Name, "credential_id": credential.Id}})
		failed(audit.ReasonWebAuthnClone, &u)
		JSONResponse(w, loginResponse{Success: false, Message: "This security key was refused because it may have been copied. Use another key or ask your administrator to reset your keys."}, http.StatusUnauthorized)
		return
	}
	if err != nil {
		log.Warnf("security key sign-in of %s failed: %s", u.Username, fido2.Detail(err))
		failed(audit.ReasonWebAuthnFailed, &u)
		JSONResponse(w, loginResponse{Success: false, Message: "The security key was not accepted. " + restart}, http.StatusUnauthorized)
		return
	}
	if err := models.RecordWebAuthnCredentialUse(&credential); err != nil {
		log.Error(err)
		JSONResponse(w, loginResponse{Success: false, Message: "Error completing the login"}, http.StatusInternalServerError)
		return
	}
	as.completeLogin(w, u, ceremony.NewPasswordHash, clientIP, "webauthn")
}

// Logout (/api/logout) ends the session the request was made with. A
// request made with an API key has no session to end.
func (as *Server) Logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}
	if ctx.Get(r, "auth_method") == mid.AuthMethodSession {
		if err := models.DeleteSession(ctx.Get(r, "api_key").(string)); err != nil {
			log.Error(err)
		}
		record(r, audit.EventLogout, nil, nil)
	}
	JSONResponse(w, models.Response{Success: true, Message: "Signed out"}, http.StatusOK)
}

// requireSession refuses a request that was not made from a login session.
// A user's own security keys are only managed from the web interface: an
// API key, which works without a security key, must not be able to add or
// remove one.
func requireSession(w http.ResponseWriter, r *http.Request) bool {
	if ctx.Get(r, "auth_method") == mid.AuthMethodSession {
		return true
	}
	JSONResponse(w, models.Response{Success: false, Message: "Security keys can only be changed while signed in to the web interface, not with an API key"}, http.StatusForbidden)
	return false
}

// webAuthnOverview is what a user sees of their own security keys.
type webAuthnOverview struct {
	// Configured: the server can register and use security keys.
	Configured bool   `json:"configured"`
	RPID       string `json:"rp_id"`
	// Required: the policy demands a key of this user, so the last one
	// cannot be deleted.
	Required    bool                        `json:"required"`
	Credentials []models.WebAuthnCredential `json:"credentials"`
}

// WebAuthnCredentials (/api/webauthn/credentials) lists the caller's keys.
func (as *Server) WebAuthnCredentials(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}
	u := ctx.Get(r, "user").(models.User)
	credentials, err := models.GetWebAuthnCredentials(u.Id)
	if err != nil {
		log.Error(err)
		JSONResponse(w, models.Response{Success: false, Message: "Error loading the security keys"}, http.StatusInternalServerError)
		return
	}
	JSONResponse(w, webAuthnOverview{Configured: fido2.Enabled(), RPID: fido2.RPID(),
		Required: fido2.Required(u, len(credentials)), Credentials: credentials}, http.StatusOK)
}

// WebAuthnCredential (/api/webauthn/credentials/{id}) renames (PUT) or
// deletes (DELETE) one of the caller's keys. The last key cannot be
// deleted while the policy requires one.
func (as *Server) WebAuthnCredential(w http.ResponseWriter, r *http.Request) {
	u := ctx.Get(r, "user").(models.User)
	id, _ := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	credential, err := models.GetWebAuthnCredential(id, u.Id)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "Security key not found"}, http.StatusNotFound)
		return
	}
	switch r.Method {
	case http.MethodPut:
		if !requireSession(w, r) {
			return
		}
		req := struct {
			Name string `json:"name"`
		}{}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "Invalid request"}, http.StatusBadRequest)
			return
		}
		renamed, err := models.RenameWebAuthnCredential(id, u.Id, req.Name)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusBadRequest)
			return
		}
		recordIn(r, u.OrganizationId, audit.EventWebAuthnRenamed, userTarget(u),
			map[string]any{"credential_id": id, "name": map[string]string{"from": credential.Name, "to": renamed.Name}})
		JSONResponse(w, renamed, http.StatusOK)
	case http.MethodDelete:
		if !requireSession(w, r) {
			return
		}
		count, err := models.CountWebAuthnCredentials(u.Id)
		if err != nil {
			log.Error(err)
			JSONResponse(w, models.Response{Success: false, Message: "Error deleting the security key"}, http.StatusInternalServerError)
			return
		}
		if count <= 1 && fido2.Required(u, count) {
			JSONResponse(w, models.Response{Success: false, Message: "A security key is required for your account. Register another key before you delete this one."}, http.StatusConflict)
			return
		}
		if err := models.DeleteWebAuthnCredential(id, u.Id); err != nil {
			log.Error(err)
			JSONResponse(w, models.Response{Success: false, Message: "Error deleting the security key"}, http.StatusInternalServerError)
			return
		}
		recordIn(r, u.OrganizationId, audit.EventWebAuthnDeleted, userTarget(u),
			map[string]any{"credential": credential.Name, "credential_id": id, "remaining": count - 1})
		JSONResponse(w, models.Response{Success: true, Message: "Security key deleted"}, http.StatusOK)
	default:
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
	}
}

// WebAuthnRegisterBegin (/api/webauthn/register/begin) starts adding a key
// to the caller's account and answers with the challenge.
func (as *Server) WebAuthnRegisterBegin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}
	if !requireSession(w, r) {
		return
	}
	u := ctx.Get(r, "user").(models.User)
	credentials, err := models.GetWebAuthnCredentials(u.Id)
	if err != nil {
		log.Error(err)
		JSONResponse(w, models.Response{Success: false, Message: "Error starting the registration"}, http.StatusInternalServerError)
		return
	}
	if len(credentials) >= models.MaxWebAuthnCredentialsPerUser {
		JSONResponse(w, models.Response{Success: false, Message: models.ErrTooManyWebAuthnCredentials.Error()}, http.StatusBadRequest)
		return
	}
	options, session, err := fido2.BeginRegistration(u, credentials)
	if errors.Is(err, fido2.ErrNotConfigured) {
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusServiceUnavailable)
		return
	}
	if err != nil {
		log.Error(err)
		JSONResponse(w, models.Response{Success: false, Message: "Error starting the registration"}, http.StatusInternalServerError)
		return
	}
	token := as.ceremonies.Put(fido2.Ceremony{Kind: fido2.KindRegistration, UserID: u.Id, Session: *session})
	JSONResponse(w, map[string]any{"registration_token": token, "options": options}, http.StatusOK)
}

// WebAuthnRegisterFinish (/api/webauthn/register/finish) takes the answer
// of the new key and stores it.
func (as *Server) WebAuthnRegisterFinish(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}
	if !requireSession(w, r) {
		return
	}
	u := ctx.Get(r, "user").(models.User)
	answer, err := readWebAuthnAnswer(r)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusBadRequest)
		return
	}
	ceremony, ok := as.ceremonies.Take(answer.RegistrationToken)
	if !ok || ceremony.Kind != fido2.KindRegistration || ceremony.UserID != u.Id {
		JSONResponse(w, models.Response{Success: false, Message: "The registration has expired or was already used. Start again."}, http.StatusBadRequest)
		return
	}
	credentials, err := models.GetWebAuthnCredentials(u.Id)
	if err != nil {
		log.Error(err)
		JSONResponse(w, models.Response{Success: false, Message: "Error registering the security key"}, http.StatusInternalServerError)
		return
	}
	credential, err := fido2.FinishRegistration(u, credentials, ceremony.Session, answer.Credential)
	if err != nil {
		log.Warnf("security key registration of %s failed: %s", u.Username, fido2.Detail(err))
		JSONResponse(w, models.Response{Success: false, Message: "The security key could not be registered"}, http.StatusBadRequest)
		return
	}
	credential.Name = answer.Name
	if err := models.PostWebAuthnCredential(&credential); err != nil {
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusBadRequest)
		return
	}
	recordIn(r, u.OrganizationId, audit.EventWebAuthnRegistered, userTarget(u),
		map[string]any{"credential": credential.Name, "credential_id": credential.Id})
	JSONResponse(w, credential, http.StatusCreated)
}

// UserWebAuthnReset (/api/users/{id}/webauthn, DELETE) removes every
// security key of a user and ends their sessions: the way back in for
// somebody who lost their key. An Org Admin can do this for the users of
// their own organization, a Super Admin for everybody. Afterwards the
// user signs in with the password and, where a key is required, registers
// a new one on the spot.
func (as *Server) UserWebAuthnReset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}
	id, _ := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	currentUser := ctx.Get(r, "user").(models.User)
	isSuperAdmin, err := currentUser.IsSuperAdmin()
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
		return
	}
	target, err := models.GetUser(id)
	// A user of another organization is answered like one that does not
	// exist, so the ids of other organizations cannot be probed.
	if err != nil || (!isSuperAdmin && target.OrganizationId != currentUser.OrganizationId) {
		JSONResponse(w, models.Response{Success: false, Message: "User not found"}, http.StatusNotFound)
		return
	}
	if !isSuperAdmin && target.Role.Slug == models.RoleSuperAdmin {
		JSONResponse(w, models.Response{Success: false, Message: http.StatusText(http.StatusForbidden)}, http.StatusForbidden)
		return
	}
	removed, err := models.DeleteWebAuthnCredentials(target.Id)
	if err != nil {
		log.Error(err)
		JSONResponse(w, models.Response{Success: false, Message: "Error resetting the security keys"}, http.StatusInternalServerError)
		return
	}
	if target.Id != currentUser.Id {
		if err := models.DeleteUserSessions(target.Id); err != nil {
			log.Error(err)
		}
	}
	recordIn(r, target.OrganizationId, audit.EventWebAuthnReset, userTarget(target), map[string]any{"credentials_removed": removed})
	JSONResponse(w, models.Response{Success: true, Message: "Security keys reset", Data: map[string]int{"credentials_removed": removed}}, http.StatusOK)
}

// OrganizationSecurity (/api/organizations/me/security) reads (GET) or
// changes (PUT) the login policy of the organization the request works
// in: whether a security key is required and whether API keys are
// accepted. The route requires the modify_system permission (Org Admin).
func (as *Server) OrganizationSecurity(w http.ResponseWriter, r *http.Request) {
	oid := ctx.Get(r, "organization_id").(int64)
	org, err := models.GetOrganization(oid)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "Organization not found"}, http.StatusNotFound)
		return
	}
	type policy struct {
		RequireFIDO2    bool `json:"require_fido2"`
		APIKeysDisabled bool `json:"api_keys_disabled"`
		// WebAuthnConfigured: require_fido2 can be switched on.
		WebAuthnConfigured bool `json:"webauthn_configured"`
	}
	switch r.Method {
	case http.MethodGet:
		JSONResponse(w, policy{org.RequireFIDO2, org.APIKeysDisabled, fido2.Enabled()}, http.StatusOK)
	case http.MethodPut:
		req := policy{}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "Invalid request"}, http.StatusBadRequest)
			return
		}
		// Requiring a key nobody can register would lock the organization out.
		if req.RequireFIDO2 && !org.RequireFIDO2 && !fido2.Enabled() {
			JSONResponse(w, models.Response{Success: false, Message: fido2.ErrNotConfigured.Error() + ". Add the webauthn section to config.json first."}, http.StatusBadRequest)
			return
		}
		updated, err := models.SetOrganizationSecurity(oid, req.RequireFIDO2, req.APIKeysDisabled)
		if err != nil {
			log.Error(err)
			JSONResponse(w, models.Response{Success: false, Message: "Error saving the policy"}, http.StatusInternalServerError)
			return
		}
		changes := map[string]any{}
		if org.RequireFIDO2 != updated.RequireFIDO2 {
			changes["require_fido2"] = updated.RequireFIDO2
		}
		if org.APIKeysDisabled != updated.APIKeysDisabled {
			changes["api_keys_disabled"] = updated.APIKeysDisabled
		}
		if len(changes) > 0 {
			record(r, audit.EventOrganizationSecurityChanged, organizationTarget(updated), changes)
		}
		JSONResponse(w, policy{updated.RequireFIDO2, updated.APIKeysDisabled, fido2.Enabled()}, http.StatusOK)
	default:
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
	}
}
