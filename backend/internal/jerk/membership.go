package jerk

import (
	"backend/internal/httpx"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

type addHolderRequest struct {
	UserID uuid.UUID `json:"user_id"`
}

func (h *Handler) createMembership(w http.ResponseWriter, r *http.Request) {
	// role_id will be taken from /api/roles/role_id/holders or smth
	roleID, ok := httpx.PathUUID(r, "role_id")
	if !ok {
		httpx.WriteError(w, http.StatusBadRequest, "invalid role_id")
		return
	}

	var req addHolderRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}
	// a body of {} or a misspelled key decodes fine but leaves UserID empty
	if req.UserID == uuid.Nil {
		httpx.WriteError(w, http.StatusBadRequest, "user_id is required")
		return
	}

	// AddMembership takes userID first, then roleID
	err = h.memberships.AddMembership(r.Context(), req.UserID, roleID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
