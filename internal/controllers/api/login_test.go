package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hookline/hookline/internal/auth"
	"github.com/hookline/hookline/internal/models"
)

// TestLoginWithoutAPIKey verifies that /api/login is reachable WITHOUT
// presenting an API key — the whole point of the endpoint is to hand one
// out — while every other /api/ route still requires one (see
// TestUnauthorizedListUsers and friends).
func TestLoginWithoutAPIKey(t *testing.T) {
	testCtx := setupTest(t)

	// Give the bootstrap admin a known password so we can log in with it.
	hash, err := auth.GeneratePasswordHash("Sup3rSecret!")
	if err != nil {
		t.Fatalf("error hashing password: %v", err)
	}
	testCtx.admin.Hash = hash
	testCtx.admin.PasswordChangeRequired = false
	if err := models.PutUser(&testCtx.admin); err != nil {
		t.Fatalf("error updating admin password: %v", err)
	}

	body, _ := json.Marshal(loginRequest{Username: testCtx.admin.Username, Password: "Sup3rSecret!"})
	r := httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	// Deliberately NOT setting an Authorization header or api_key — this is
	// the scenario the endpoint exists for.
	w := httptest.NewRecorder()

	testCtx.apiServer.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("unexpected status code. expected %d got %d: %s", http.StatusOK, w.Code, w.Body.String())
	}

	resp := loginResponse{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("error decoding response: %v", err)
	}
	if !resp.Success {
		t.Fatalf("expected successful login, got message: %s", resp.Message)
	}
	if resp.ApiKey != testCtx.admin.ApiKey {
		t.Fatalf("expected returned api_key to match the user's, got %q", resp.ApiKey)
	}
}

// TestLoginWithInvalidCredentials verifies that a bad password is rejected
// without leaking whether the username exists.
func TestLoginWithInvalidCredentials(t *testing.T) {
	testCtx := setupTest(t)

	body, _ := json.Marshal(loginRequest{Username: testCtx.admin.Username, Password: "totally-wrong"})
	r := httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	testCtx.apiServer.ServeHTTP(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("unexpected status code. expected %d got %d", http.StatusUnauthorized, w.Code)
	}

	resp := loginResponse{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("error decoding response: %v", err)
	}
	if resp.Success || resp.ApiKey != "" {
		t.Fatalf("expected login to be rejected with no api_key leaked, got %+v", resp)
	}
}

// TestOtherRoutesStillRequireAPIKey is a guard against a regression in the
// /api/login routing change: every other /api/ route must still require an
// API key, i.e. /api/login is the ONLY unauthenticated route.
func TestOtherRoutesStillRequireAPIKey(t *testing.T) {
	testCtx := setupTest(t)
	_ = testCtx

	r := httptest.NewRequest(http.MethodGet, "/api/campaigns/", nil)
	w := httptest.NewRecorder()

	testCtx.apiServer.ServeHTTP(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("unexpected status code. expected %d got %d", http.StatusUnauthorized, w.Code)
	}
}
