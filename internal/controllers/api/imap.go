package api

import (
	"encoding/json"
	"net/http"
	"time"

	ctx "github.com/hookline/hookline/internal/context"
	"github.com/hookline/hookline/internal/imap"
	"github.com/hookline/hookline/internal/models"
)

// IMAPServerValidate handles requests for the /api/imapserver/validate endpoint
func (as *Server) IMAPServerValidate(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		JSONResponse(w, models.Response{Success: false, Message: "Only POSTs allowed"}, http.StatusBadRequest)
	case "POST":
		im := models.IMAP{}
		err := json.NewDecoder(r.Body).Decode(&im)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "Invalid request"}, http.StatusBadRequest)
			return
		}
		// An OAuth2 login is tested with what is stored: the client secret
		// and the tokens never travel back to the browser.
		if im.AuthType == models.IMAPAuthTypeOAuth2 {
			stored, err := models.GetIMAP(ctx.Get(r, "user_id").(int64))
			if err != nil || len(stored) == 0 || stored[0].AuthType != models.IMAPAuthTypeOAuth2 {
				JSONResponse(w, models.Response{Success: false, Message: "Save the OAuth2 settings and connect the account first."}, http.StatusOK)
				return
			}
			im = stored[0]
		}
		err = imap.Validate(&im)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusOK)
			return
		}
		JSONResponse(w, models.Response{Success: true, Message: "Successful login."}, http.StatusCreated)
	}
}

// IMAPServer handles requests for the /api/imapserver/ endpoint
func (as *Server) IMAPServer(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		ss, err := models.GetIMAP(ctx.Get(r, "user_id").(int64))
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
			return
		}
		for i := range ss {
			ss[i].OAuthClientSecret = ""
		}
		JSONResponse(w, ss, http.StatusOK)

	// POST: Update database
	case "POST":
		im := models.IMAP{}
		err := json.NewDecoder(r.Body).Decode(&im)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "Invalid data. Please check your IMAP settings."}, http.StatusBadRequest)
			return
		}
		im.ModifiedDate = time.Now().UTC()
		im.UserId = ctx.Get(r, "user_id").(int64)
		err = models.PostIMAP(&im, ctx.Get(r, "user_id").(int64))
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusBadRequest)
			return
		}
		JSONResponse(w, models.Response{Success: true, Message: "Successfully saved IMAP settings."}, http.StatusCreated)
	}
}
