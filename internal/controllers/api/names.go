package api

import (
	"errors"
	"net/http"

	"github.com/hookline/hookline/internal/models"
)

// saveErrorStatus is the HTTP status for a failed save: 409 when the name
// is already taken in the organization, 400 for tags that cannot be
// stored and attachments the policy refuses, otherwise fallback.
func saveErrorStatus(err error, fallback int) int {
	switch {
	case errors.Is(err, models.ErrNameInUse):
		return http.StatusConflict
	case errors.Is(err, models.ErrTooManyTags), errors.Is(err, models.ErrTagNameTooLong),
		errors.Is(err, models.ErrAttachmentNotAllowed):
		return http.StatusBadRequest
	}
	return fallback
}
