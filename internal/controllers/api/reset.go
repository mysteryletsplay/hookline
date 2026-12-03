package api

import (
	"github.com/hookline/hookline/internal/audit"
	"net/http"

	"github.com/hookline/hookline/internal/auth"
	ctx "github.com/hookline/hookline/internal/context"
	"github.com/hookline/hookline/internal/models"
)

// Reset (/api/reset) resets the currently authenticated user's API key
func (as *Server) Reset(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "POST":
		u := ctx.Get(r, "user").(models.User)
		u.ApiKey = auth.GenerateSecureKey(auth.APIKeyLength)
		err := models.PutUser(&u)
		if err != nil {
			http.Error(w, "Error setting API Key", http.StatusInternalServerError)
		} else {
			recordIn(r, u.OrganizationId, audit.EventAPIKeyReset, userTarget(u), nil)
			JSONResponse(w, models.Response{Success: true, Message: "API Key successfully reset!", Data: u.ApiKey}, http.StatusOK)
		}
	}
}
