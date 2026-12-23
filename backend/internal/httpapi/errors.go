package httpapi

import (
	"errors"
	"log"
	"net/http"

	"backend/internal/httpx"
	"backend/internal/repository"
	"backend/internal/service"
)

// writeServiceERror writes the HTTP status for an error
// from the service layer
func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	// No name given
	case errors.Is(err, service.ErrEmptyName):
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
	// Missing subject
	case errors.Is(err, repository.ErrOrgNotFound),
		errors.Is(err, repository.ErrTeamNotFound),
		errors.Is(err, repository.ErrRoleNotFound):
		httpx.WriteError(w, http.StatusNotFound, err.Error())
	// Archived subjects or already a member
	case errors.Is(err, service.ErrOrgArchived),
		errors.Is(err, service.ErrTeamArchived),
		errors.Is(err, service.ErrRoleArchived),
		errors.Is(err, repository.ErrAlreadyMember):
		httpx.WriteError(w, http.StatusConflict, err.Error())
	default:
		log.Printf("unknown error: %v", err)
		httpx.WriteError(w, http.StatusInternalServerError, "unknown error")
	}
}
