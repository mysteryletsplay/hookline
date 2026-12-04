package api

import (
	"errors"
	"net/http"

	"github.com/hookline/hookline/internal/models"
)

// saveErrorStatus is the HTTP status for a failed save: 409 when the name
// is already taken in the organization, otherwise fallback.
func saveErrorStatus(err error, fallback int) int {
	if errors.Is(err, models.ErrNameInUse) {
		return http.StatusConflict
	}
	return fallback
}
