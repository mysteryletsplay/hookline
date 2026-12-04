package api

import (
	"encoding/json"
	"net/http"

	"github.com/hookline/hookline/internal/models"
)

// attachmentInspectMaxBytes bounds the request: the largest attachment,
// base64 encoded, plus room for the name.
const attachmentInspectMaxBytes = models.MaxAttachmentSize*4/3 + 64<<10

// AttachmentInspect (POST /api/attachments/inspect) checks an uploaded
// file before its template is saved: whether HookLine will send it, and
// whether it contains the picture that records opening it. Nothing is
// stored, so it needs no organization scope.
func (as *Server) AttachmentInspect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, attachmentInspectMaxBytes)
	var a models.Attachment
	if err := json.NewDecoder(r.Body).Decode(&a); err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "The file is too large or the request is invalid"}, http.StatusBadRequest)
		return
	}
	JSONResponse(w, models.InspectAttachment(a), http.StatusOK)
}
