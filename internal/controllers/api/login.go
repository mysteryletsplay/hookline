package api

import (
	"encoding/json"
	"github.com/hookline/hookline/internal/audit"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/hookline/hookline/internal/auth"
	"github.com/hookline/hookline/internal/fido2"
	log "github.com/hookline/hookline/internal/logger"
	"github.com/hookline/hookline/internal/models"
)

// loginRequest is the payload for exchanging a username/password for an API key.
type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	// NewPassword is only needed when the account is flagged
	// password_change_required (e.g. the bootstrap admin on first login).
	NewPassword string `json:"new_password"`
}

// loginResponse is returned on a successful login. ApiKey is the bearer
// token the frontend should attach to every subsequent /api/ request
// (either as `Authorization: Bearer <ApiKey>` or `?api_key=<ApiKey>`).
type loginResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	ApiKey  string `json:"api_key,omitempty"`
	// Token is the session token the web interface sends as its Bearer
	// token until ExpiresDate. Unlike the API key it ends with a logout.
	Token       string     `json:"token,omitempty"`
	ExpiresDate *time.Time `json:"expires_date,omitempty"`
	// LoginToken and WebAuthn are set, with status 202, when the password
	// was right and the login continues at /api/login/webauthn.
	LoginToken string        `json:"login_token,omitempty"`
	WebAuthn   *webAuthnStep `json:"webauthn,omitempty"`
	// PasswordChangeRequired tells the client that the credentials were
	// correct but the login must be repeated with a new_password.
	PasswordChangeRequired bool `json:"password_change_required,omitempty"`
	// User is a pointer so that omitempty actually elides it on failure —
	// encoding/json's omitempty never elides a non-pointer struct value
	// (it's never considered "empty"), which would otherwise leak a
	// zero-valued user object in error responses.
	User *models.User `json:"user,omitempty"`
}

// webAuthnStep tells the client what to do with its security key: use a
// registered one ("login") or register the first one ("register"). Options
// are the publicKey options for navigator.credentials.get or .create.
type webAuthnStep struct {
	Mode    string `json:"mode"`
	Options any    `json:"options"`
}

// maxLoginUsernameLength bounds what is accepted (and used as part of a
// rate limiter key) as a username.
const maxLoginUsernameLength = 255

// dummyPasswordHash is compared against when the username doesn't exist,
// so that a login attempt costs one bcrypt comparison either way and its
// duration doesn't reveal which usernames are registered.
var dummyPasswordHash = func() string {
	hash, err := auth.GeneratePasswordHash(auth.GenerateSecureKey(auth.APIKeyLength))
	if err != nil {
		log.Error(err)
	}
	return hash
}()

// Login exchanges a username and password for the user's API key. Unlike
// every other route in this package, this one is intentionally registered
// OUTSIDE of the /api/ subrouter's RequireAPIKey middleware (see
// registerRoutes in server.go) — a caller obviously can't present an API
// key before they have one.
//
// This is a JSON-API-native alternative to the legacy session-cookie login
// at /login (controllers/route.go), which the React frontend cannot use
// directly since RequireAPIKey never accepts a session cookie.
//
// Attempts are rate limited per remote address and username. An account
// flagged password_change_required only gets in once the request also
// carries a new_password that satisfies the password policy.
//
// An account with a security key, or one whose organization requires
// one, is answered with 202 and a login_token instead: the login is then
// completed at /api/login/webauthn (see LoginWebAuthn).
func (as *Server) Login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	if r.Method == "OPTIONS" {
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept")
		return
	}
	if r.Method != "POST" {
		JSONResponse(w, loginResponse{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}
	lr := &loginRequest{}
	if err := json.NewDecoder(r.Body).Decode(lr); err != nil {
		JSONResponse(w, loginResponse{Success: false, Message: "Invalid JSON structure"}, http.StatusBadRequest)
		return
	}
	if lr.Username == "" || len(lr.Username) > maxLoginUsernameLength {
		JSONResponse(w, loginResponse{Success: false, Message: "Invalid username or password"}, http.StatusUnauthorized)
		return
	}
	// The key includes the username because behind a reverse proxy every
	// request arrives from the proxy's address; limiting on the address
	// alone would let one client lock everybody out.
	clientIP, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		clientIP = r.RemoteAddr
	}
	failed := func(reason string, u *models.User) {
		e := audit.Event{Event: audit.EventLoginFailure, Outcome: audit.OutcomeFailure, Reason: reason,
			Actor: &audit.Actor{Username: lr.Username}, SourceIP: clientIP}
		if u != nil {
			e.Actor, e.OrganizationID = auditActor(*u), u.OrganizationId
		}
		audit.Record(e)
	}
	if !as.limiter.Allow(clientIP + "|" + strings.ToLower(lr.Username)) {
		failed(audit.ReasonRateLimited, nil)
		JSONResponse(w, loginResponse{Success: false, Message: "Too many login attempts. Try again in a minute."}, http.StatusTooManyRequests)
		return
	}
	u, err := models.GetUserByUsername(lr.Username)
	if err != nil {
		// Only run for its duration, so an unknown username takes as long
		// as a wrong password; the result does not matter.
		_ = auth.ValidatePassword(lr.Password, dummyPasswordHash)
		// Deliberately the same message as an invalid password, so this
		// endpoint doesn't leak which usernames exist.
		failed(audit.ReasonUnknownUser, nil)
		JSONResponse(w, loginResponse{Success: false, Message: "Invalid username or password"}, http.StatusUnauthorized)
		return
	}
	if err := auth.ValidatePassword(lr.Password, u.Hash); err != nil {
		failed(audit.ReasonInvalidPassword, &u)
		JSONResponse(w, loginResponse{Success: false, Message: "Invalid username or password"}, http.StatusUnauthorized)
		return
	}
	if u.AccountLocked {
		failed(audit.ReasonAccountLocked, &u)
		JSONResponse(w, loginResponse{Success: false, Message: "Account locked"}, http.StatusForbidden)
		return
	}
	newHash := ""
	if u.PasswordChangeRequired {
		if lr.NewPassword == "" {
			failed(audit.ReasonPasswordChange, &u)
			JSONResponse(w, loginResponse{Success: false, Message: "You must choose a new password before you can sign in", PasswordChangeRequired: true}, http.StatusForbidden)
			return
		}
		if lr.NewPassword == lr.Password {
			JSONResponse(w, loginResponse{Success: false, Message: auth.ErrReusedPassword.Error(), PasswordChangeRequired: true}, http.StatusBadRequest)
			return
		}
		if err := auth.CheckPasswordPolicy(lr.NewPassword); err != nil {
			JSONResponse(w, loginResponse{Success: false, Message: err.Error(), PasswordChangeRequired: true}, http.StatusBadRequest)
			return
		}
		newHash, err = auth.GeneratePasswordHash(lr.NewPassword)
		if err != nil {
			log.Error(err)
			JSONResponse(w, loginResponse{Success: false, Message: "Error setting the new password"}, http.StatusInternalServerError)
			return
		}
	}
	// The password is right. Whoever has a security key, or must have one,
	// continues with the second step; the new password is only stored once
	// that has succeeded as well.
	credentials, err := models.GetWebAuthnCredentials(u.Id)
	if err != nil {
		log.Error(err)
		JSONResponse(w, loginResponse{Success: false, Message: "Error completing the login"}, http.StatusInternalServerError)
		return
	}
	if len(credentials) == 0 && !fido2.Required(u, 0) {
		as.completeLogin(w, u, newHash, clientIP, "password")
		return
	}
	if !fido2.Enabled() {
		// Never fall back to the password alone.
		log.Errorf("login of %s needs a security key, but the webauthn section of the configuration is missing", u.Username)
		failed(audit.ReasonWebAuthnUnavailable, &u)
		JSONResponse(w, loginResponse{Success: false, Message: "This account signs in with a security key, which is not configured on this server. Ask your administrator."}, http.StatusServiceUnavailable)
		return
	}
	step := &webAuthnStep{}
	ceremony := fido2.Ceremony{UserID: u.Id, NewPasswordHash: newHash}
	if len(credentials) > 0 {
		options, session, err := fido2.BeginLogin(u, credentials)
		if err != nil {
			log.Error(err)
			JSONResponse(w, loginResponse{Success: false, Message: "Error starting the security key sign-in"}, http.StatusInternalServerError)
			return
		}
		step.Mode, step.Options = fido2.KindLogin, options
		ceremony.Kind, ceremony.Session = fido2.KindLogin, *session
	} else {
		options, session, err := fido2.BeginRegistration(u, credentials)
		if err != nil {
			log.Error(err)
			JSONResponse(w, loginResponse{Success: false, Message: "Error starting the security key registration"}, http.StatusInternalServerError)
			return
		}
		step.Mode, step.Options = fido2.KindLoginRegistration, options
		ceremony.Kind, ceremony.Session = fido2.KindLoginRegistration, *session
	}
	JSONResponse(w, loginResponse{Success: true, Message: "Security key required", LoginToken: as.ceremonies.Put(ceremony), WebAuthn: step}, http.StatusAccepted)
}

// completeLogin finishes a login whose every step has succeeded: it stores
// a password chosen on the way, starts the session and answers with it.
func (as *Server) completeLogin(w http.ResponseWriter, u models.User, newHash, clientIP, method string) {
	if newHash != "" {
		u.Hash = newHash
		u.PasswordChangeRequired = false
	}
	u.LastLogin = time.Now().UTC()
	if err := models.PutUser(&u); err != nil {
		log.Error(err)
		JSONResponse(w, loginResponse{Success: false, Message: "Error completing the login"}, http.StatusInternalServerError)
		return
	}
	token, session, err := models.CreateSession(u.Id)
	if err != nil {
		log.Error(err)
		JSONResponse(w, loginResponse{Success: false, Message: "Error completing the login"}, http.StatusInternalServerError)
		return
	}
	if newHash != "" {
		audit.Record(audit.Event{Event: audit.EventPasswordChanged, Outcome: audit.OutcomeSuccess, OrganizationID: u.OrganizationId,
			Actor: auditActor(u), Target: userTarget(u), SourceIP: clientIP, Details: map[string]any{"forced": true}})
	}
	audit.Record(audit.Event{Event: audit.EventLoginSuccess, Outcome: audit.OutcomeSuccess, OrganizationID: u.OrganizationId,
		Actor: auditActor(u), SourceIP: clientIP, Details: map[string]any{"method": method}})
	u.SecurityKeys, _ = models.CountWebAuthnCredentials(u.Id)
	res := loginResponse{Success: true, Message: "Login successful", Token: token, ExpiresDate: &session.ExpiresDate, User: &u}
	// The API key is still handed out for scripts that sign in to fetch
	// it, unless the organization has switched API keys off.
	if u.Organization.APIKeysDisabled {
		u.ApiKey = ""
	}
	res.ApiKey = u.ApiKey
	JSONResponse(w, res, http.StatusOK)
}
