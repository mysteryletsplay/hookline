package api

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"sync"
	"time"

	ctx "github.com/hookline/hookline/internal/context"
	log "github.com/hookline/hookline/internal/logger"
	"github.com/hookline/hookline/internal/models"
)

// OAuth2 sign-in for the reporting mailbox. Ported from Gophish-NG, where
// the flow hangs on the browser session of the server-rendered UI. The
// HookLine dashboard has no session, only an API key the provider's
// redirect cannot carry, so the pending sign-in is kept on the server
// instead: the random state names the user who started it, is valid for a
// few minutes and can be used once.

// OAuthCallbackPath is where the provider sends the browser back to. It
// has to be registered as redirect URI at the provider, behind the
// dashboard's own address.
const OAuthCallbackPath = "/api/imap/oauth/callback"

// oauthStateTTL is how long a started sign-in may take.
const oauthStateTTL = 10 * time.Minute

type oauthPending struct {
	userID  int64
	origin  string
	expires time.Time
}

// oauthStates holds the sign-ins that were started and not finished yet.
type oauthStates struct {
	mu      sync.Mutex
	pending map[string]oauthPending
}

func newOAuthStates() *oauthStates {
	return &oauthStates{pending: map[string]oauthPending{}}
}

// start remembers a sign-in and returns its state.
func (s *oauthStates) start(userID int64, origin string) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	state := base64.RawURLEncoding.EncodeToString(b)
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for k, p := range s.pending {
		// Expired ones go, and a user has one sign-in at a time.
		if now.After(p.expires) || p.userID == userID {
			delete(s.pending, k)
		}
	}
	s.pending[state] = oauthPending{userID: userID, origin: origin, expires: now.Add(oauthStateTTL)}
	return state, nil
}

// take returns the sign-in a state belongs to and forgets it, so that a
// state works exactly once.
func (s *oauthStates) take(state string) (oauthPending, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.pending[state]
	if !ok {
		return oauthPending{}, false
	}
	delete(s.pending, state)
	if time.Now().After(p.expires) {
		return oauthPending{}, false
	}
	return p, true
}

// dashboardOrigin validates the address the dashboard says it is served
// from: scheme and host only.
func dashboardOrigin(raw string) (string, bool) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" ||
		(u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return "", false
	}
	return u.Scheme + "://" + u.Host, true
}

// oauthMailbox returns the caller's mailbox if it is set up for OAuth2.
func oauthMailbox(uid int64) (models.IMAP, bool) {
	ims, err := models.GetIMAP(uid)
	if err != nil || len(ims) == 0 || ims[0].AuthType != models.IMAPAuthTypeOAuth2 {
		return models.IMAP{}, false
	}
	return ims[0], true
}

type oauthAuthorizeRequest struct {
	// Origin is the address the dashboard is opened at, e.g.
	// https://hookline.example.com. The provider sends the browser back
	// to OAuthCallbackPath below it.
	Origin string `json:"origin"`
}

type oauthAuthorizeResponse struct {
	URL         string `json:"url"`
	RedirectURI string `json:"redirect_uri"`
}

// IMAPOAuthAuthorize (POST /api/imap/oauth/authorize) starts the sign-in
// for the caller's saved OAuth2 mailbox and returns the address of the
// provider's consent screen.
func (as *Server) IMAPOAuthAuthorize(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}
	req := oauthAuthorizeRequest{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "Invalid request"}, http.StatusBadRequest)
		return
	}
	origin, ok := dashboardOrigin(req.Origin)
	if !ok {
		JSONResponse(w, models.Response{Success: false, Message: "Invalid origin"}, http.StatusBadRequest)
		return
	}
	uid := ctx.Get(r, "user_id").(int64)
	im, ok := oauthMailbox(uid)
	if !ok {
		JSONResponse(w, models.Response{Success: false, Message: "Save the OAuth2 settings of the mailbox first."}, http.StatusBadRequest)
		return
	}
	state, err := as.oauthStates.start(uid, origin)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
		return
	}
	redirectURI := origin + OAuthCallbackPath
	authURL, err := models.OAuthAuthCodeURL(&im, redirectURI, state)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusBadRequest)
		return
	}
	JSONResponse(w, oauthAuthorizeResponse{URL: authURL, RedirectURI: redirectURI}, http.StatusOK)
}

// IMAPOAuthDisconnect (POST /api/imap/oauth/disconnect) forgets the
// account connected to the caller's mailbox.
func (as *Server) IMAPOAuthDisconnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}
	if err := models.DisconnectOAuth(ctx.Get(r, "user_id").(int64)); err != nil {
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
		return
	}
	JSONResponse(w, models.Response{Success: true, Message: "Account disconnected"}, http.StatusOK)
}

// IMAPOAuthCallback (GET /api/imap/oauth/callback) is where the provider
// sends the browser after the consent screen. The request carries no API
// key; the state proves which sign-in it finishes. The browser is sent on
// to the settings page with the outcome.
func (as *Server) IMAPOAuthCallback(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	pending, ok := as.oauthStates.take(q.Get("state"))
	if !ok {
		// Without a known state there is no trusted address to go back to.
		http.Error(w, "This sign-in has expired or was already used. Start again from the reporting mailbox settings.", http.StatusBadRequest)
		return
	}
	back := func(outcome string) {
		http.Redirect(w, r, pending.origin+"/settings?tab=mailbox&oauth="+outcome, http.StatusFound)
	}
	if q.Get("error") != "" {
		log.Warnf("OAuth2 sign-in for user %d was refused by the provider: %s", pending.userID, q.Get("error"))
		back("denied")
		return
	}
	im, ok := oauthMailbox(pending.userID)
	if !ok {
		back("failed")
		return
	}
	tok, err := models.ExchangeOAuthCode(r.Context(), &im, pending.origin+OAuthCallbackPath, q.Get("code"))
	if err != nil {
		log.Error(err)
		back("failed")
		return
	}
	if tok.RefreshToken == "" {
		// Without it the mailbox would stop working after an hour.
		log.Warnf("OAuth2 sign-in for user %d returned no refresh token", pending.userID)
		back("failed")
		return
	}
	if err := models.StoreOAuthToken(&im, tok); err != nil {
		log.Error(err)
		back("failed")
		return
	}
	back("connected")
}

// expireAllForTesting makes every pending sign-in look overdue.
func (s *oauthStates) expireAllForTesting() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, p := range s.pending {
		p.expires = time.Now().Add(-time.Second)
		s.pending[k] = p
	}
}
