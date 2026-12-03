package middleware

import (
	"encoding/json"
	"fmt"
	"github.com/hookline/hookline/internal/audit"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/gorilla/csrf"
	ctx "github.com/hookline/hookline/internal/context"
	"github.com/hookline/hookline/internal/models"
)

// CSRFExemptPrefixes are a list of routes that are exempt from CSRF protection
var CSRFExemptPrefixes = []string{
	"/api",
}

// CSRFExceptions is a middleware that prevents CSRF checks on routes listed in
// CSRFExemptPrefixes.
func CSRFExceptions(handler http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		for _, prefix := range CSRFExemptPrefixes {
			if strings.HasPrefix(r.URL.Path, prefix) {
				r = csrf.UnsafeSkipCheck(r)
				break
			}
		}
		handler.ServeHTTP(w, r)
	}
}

// Use allows us to stack middleware to process the request
// Example taken from https://github.com/gorilla/mux/pull/36#issuecomment-25849172
func Use(handler http.HandlerFunc, mid ...func(http.Handler) http.HandlerFunc) http.HandlerFunc {
	for _, m := range mid {
		handler = m(handler)
	}
	return handler
}

// GetContext wraps each request in a function which fills in the context for a given request.
// This includes setting the User and Session keys and values as necessary for use in later functions.
func GetContext(handler http.Handler) http.HandlerFunc {
	// Set the context here
	return func(w http.ResponseWriter, r *http.Request) {
		// Parse the request form
		err := r.ParseForm()
		if err != nil {
			http.Error(w, "Error parsing request", http.StatusInternalServerError)
		}
		// Set the context appropriately here.
		// Set the session
		session, _ := Store.Get(r, "gophish")
		// Put the session in the context so that we can
		// reuse the values in different handlers
		r = ctx.Set(r, "session", session)
		if id, ok := session.Values["id"]; ok {
			u, err := models.GetUser(id.(int64))
			if err != nil {
				r = ctx.Set(r, "user", nil)
			} else {
				r = ctx.Set(r, "user", u)
			}
		} else {
			r = ctx.Set(r, "user", nil)
		}
		handler.ServeHTTP(w, r)
		// Remove context contents
		ctx.Clear(r)
	}
}

// RequireAPIKey ensures that a valid API key is set as either the api_key GET
// parameter, or a Bearer token.
func RequireAPIKey(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		if r.Method == "OPTIONS" {
			w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
			w.Header().Set("Access-Control-Max-Age", "1000")
			w.Header().Set("Access-Control-Allow-Headers", "Origin, X-Requested-With, Content-Type, Accept, Authorization, "+OrganizationHeader)
			return
		}
		// A body that cannot be parsed simply carries no api_key.
		_ = r.ParseForm()
		ak := r.Form.Get("api_key")
		// If we can't get the API key, we'll also check for the
		// Authorization Bearer token
		if ak == "" {
			tokens, ok := r.Header["Authorization"]
			if ok && len(tokens) >= 1 {
				ak = tokens[0]
				ak = strings.TrimPrefix(ak, "Bearer ")
			}
		}
		if ak == "" {
			JSONError(w, http.StatusUnauthorized, "API Key not set")
			return
		}
		// The web interface presents the token of its login session, a
		// script the permanent API key of a user. An organization can
		// refuse the API keys of its users; sessions are not affected.
		method := AuthMethodSession
		u, err := models.GetUserBySessionToken(ak)
		if err != nil {
			method = AuthMethodAPIKey
			u, err = models.GetUserByAPIKey(ak)
			if err != nil {
				JSONError(w, http.StatusUnauthorized, "Invalid API Key")
				return
			}
			if u.Organization.APIKeysDisabled {
				JSONError(w, http.StatusForbidden, "API keys are disabled for this organization")
				return
			}
		}
		// Locking an account has to cut off its API key too, not just
		// the password login.
		if u.AccountLocked {
			JSONError(w, http.StatusUnauthorized, "Account locked")
			return
		}
		orgID, status, msg := activeOrganization(r, u)
		if status != 0 {
			JSONError(w, status, msg)
			return
		}
		recordOrganizationSwitch(r, u, orgID)
		r = ctx.Set(r, "user", u)
		r = ctx.Set(r, "user_id", u.Id)
		r = ctx.Set(r, "organization_id", orgID)
		r = ctx.Set(r, "api_key", ak)
		r = ctx.Set(r, "auth_method", method)
		handler.ServeHTTP(w, r)
	})
}

// How a request to the API was authenticated (context key "auth_method").
const (
	AuthMethodSession = "session"
	AuthMethodAPIKey  = "api_key"
)

// RequireLogin checks to see if the user is currently logged in.
// If not, the function returns a 302 redirect to the login page.
// OrganizationHeader lets a Super Admin choose which organization a request
// works in. Everyone else always works in their own organization.
const OrganizationHeader = "X-Organization-Id"

// activeOrganization returns the organization the request works in: the
// caller's own, unless a Super Admin names another one in
// OrganizationHeader. Naming a foreign organization without the
// manage_organizations permission is refused rather than ignored, so a
// client never believes it is working somewhere it is not. A non-zero
// status is the HTTP error to answer with.
func activeOrganization(r *http.Request, u models.User) (int64, int, string) {
	raw := strings.TrimSpace(r.Header.Get(OrganizationHeader))
	if raw == "" {
		return u.OrganizationId, 0, ""
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, http.StatusBadRequest, "Invalid " + OrganizationHeader + " header"
	}
	if id == u.OrganizationId {
		return id, 0, ""
	}
	isSuperAdmin, err := u.IsSuperAdmin()
	if err != nil {
		return 0, http.StatusInternalServerError, err.Error()
	}
	if !isSuperAdmin {
		return 0, http.StatusForbidden, "You may only work in your own organization"
	}
	if _, err := models.GetOrganization(id); err != nil {
		return 0, http.StatusNotFound, "Organization not found"
	}
	return id, 0, ""
}

// lastOrganization remembers which organization each account worked in on
// its previous request, so that a Super Admin moving to another one is
// written to the audit log once and not on every request.
var lastOrganization = struct {
	sync.Mutex
	byUser map[int64]int64
}{byUser: map[int64]int64{}}

// recordOrganizationSwitch writes an audit entry when the caller works in
// a different organization than on their previous request. Only a Super
// Admin can leave their own organization, so nobody else produces one.
func recordOrganizationSwitch(r *http.Request, u models.User, orgID int64) {
	lastOrganization.Lock()
	previous, seen := lastOrganization.byUser[u.Id]
	if !seen {
		previous = u.OrganizationId
	}
	lastOrganization.byUser[u.Id] = orgID
	lastOrganization.Unlock()
	if previous == orgID {
		return
	}
	audit.Record(audit.Event{
		Event:          audit.EventOrganizationSwitched,
		Outcome:        audit.OutcomeSuccess,
		OrganizationID: orgID,
		Actor:          &audit.Actor{ID: u.Id, Username: u.Username, Role: u.Role.Slug},
		Target:         &audit.Target{Type: "organization", ID: orgID},
		SourceIP:       audit.SourceIP(r),
		Details:        map[string]any{"from": previous, "to": orgID},
	})
}

func RequireLogin(handler http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if u := ctx.Get(r, "user"); u != nil {
			// If a password change is required for the user, then redirect them
			// to the login page
			currentUser := u.(models.User)
			if currentUser.PasswordChangeRequired && r.URL.Path != "/reset_password" {
				q := r.URL.Query()
				q.Set("next", r.URL.Path)
				http.Redirect(w, r, fmt.Sprintf("/reset_password?%s", q.Encode()), http.StatusTemporaryRedirect)
				return
			}
			handler.ServeHTTP(w, r)
			return
		}
		q := r.URL.Query()
		q.Set("next", r.URL.Path)
		http.Redirect(w, r, fmt.Sprintf("/login?%s", q.Encode()), http.StatusTemporaryRedirect)
	}
}

// EnforceViewOnly is a global middleware that limits the ability to edit
// objects to accounts with the PermissionModifyObjects permission.
func EnforceViewOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// If the request is for any non-GET HTTP method, e.g. POST, PUT,
		// or DELETE, we need to ensure the user has the appropriate
		// permission.
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
			user := ctx.Get(r, "user").(models.User)
			access, err := user.HasPermission(models.PermissionModifyObjects)
			if err != nil {
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				return
			}
			if !access && !isSelfService(r, user) {
				http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// isSelfService reports whether a request only maintains the caller's own
// login: changing their password or resetting their API key. A read-only
// account (the auditor role) must still be able to do both. The user
// handler itself keeps such an account from changing its role or flags.
func isSelfService(r *http.Request, u models.User) bool {
	switch {
	case r.Method == http.MethodPut && r.URL.Path == fmt.Sprintf("/api/users/%d", u.Id):
		return true
	case r.Method == http.MethodPost && r.URL.Path == "/api/reset":
		return true
	case r.URL.Path == "/api/logout":
		return true
	// Their own security keys.
	case strings.HasPrefix(r.URL.Path, "/api/webauthn/"):
		return true
	}
	return false
}

// RequirePermission checks to see if the user has the requested permission
// before executing the handler. If the request is unauthorized, a JSONError
// is returned.
func RequirePermission(perm string) func(http.Handler) http.HandlerFunc {
	return func(next http.Handler) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			user := ctx.Get(r, "user").(models.User)
			access, err := user.HasPermission(perm)
			if err != nil {
				JSONError(w, http.StatusInternalServerError, err.Error())
				return
			}
			if !access {
				JSONError(w, http.StatusForbidden, http.StatusText(http.StatusForbidden))
				return
			}
			next.ServeHTTP(w, r)
		}
	}
}

// ApplySecurityHeaders applies various security headers according to best-
// practices.
func ApplySecurityHeaders(next http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		csp := "frame-ancestors 'none';"
		w.Header().Set("Content-Security-Policy", csp)
		w.Header().Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	}
}

// JSONError returns an error in JSON format with the given
// status code and message
func JSONError(w http.ResponseWriter, c int, m string) {
	cj, _ := json.MarshalIndent(models.Response{Success: false, Message: m}, "", "  ")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(c)
	fmt.Fprintf(w, "%s", cj)
}
