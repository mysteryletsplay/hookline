package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/hookline/hookline/internal/auth"
	log "github.com/hookline/hookline/internal/logger"
	"github.com/hookline/hookline/internal/models"
)

// loginRequest is the payload for exchanging a username/password for an API key.
type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// loginResponse is returned on a successful login. ApiKey is the bearer
// token the frontend should attach to every subsequent /api/ request
// (either as `Authorization: Bearer <ApiKey>` or `?api_key=<ApiKey>`).
type loginResponse struct {
	Success bool         `json:"success"`
	Message string       `json:"message"`
	ApiKey  string        `json:"api_key,omitempty"`
	// User is a pointer so that omitempty actually elides it on failure —
	// encoding/json's omitempty never elides a non-pointer struct value
	// (it's never considered "empty"), which would otherwise leak a
	// zero-valued user object in error responses.
	User *models.User `json:"user,omitempty"`
}

// Login exchanges a username and password for the user's API key. Unlike
// every other route in this package, this one is intentionally registered
// OUTSIDE of the /api/ subrouter's RequireAPIKey middleware (see
// registerRoutes in server.go) — a caller obviously can't present an API
// key before they have one.
//
// This is a JSON-API-native alternative to the legacy session-cookie login
// at /login (controllers/route.go), which the React frontend cannot use
// directly since RequireAPIKey never accepts a session cookie.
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
	u, err := models.GetUserByUsername(lr.Username)
	if err != nil {
		// Deliberately the same message as an invalid password, so this
		// endpoint doesn't leak which usernames exist.
		JSONResponse(w, loginResponse{Success: false, Message: "Invalid username or password"}, http.StatusUnauthorized)
		return
	}
	if err := auth.ValidatePassword(lr.Password, u.Hash); err != nil {
		JSONResponse(w, loginResponse{Success: false, Message: "Invalid username or password"}, http.StatusUnauthorized)
		return
	}
	if u.AccountLocked {
		JSONResponse(w, loginResponse{Success: false, Message: "Account locked"}, http.StatusForbidden)
		return
	}
	u.LastLogin = time.Now().UTC()
	if err := models.PutUser(&u); err != nil {
		log.Error(err)
	}
	JSONResponse(w, loginResponse{Success: true, Message: "Login successful", ApiKey: u.ApiKey, User: &u}, http.StatusOK)
}
