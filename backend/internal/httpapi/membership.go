package httpapi

import (
	"backend/internal/httpx"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

// declared request structure for a holder request for type safety
type addHolderRequest struct {
	UserID uuid.UUID `json:"user_id"`
}

// createMembership handles POST /api/roles/{role_id}/holders by making the
// user in the body a holder of the role.
func (h *MembershipHandler) createMembership(w http.ResponseWriter, r *http.Request) {

	// takes role_id from /api/roles/{role_id}/holders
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

	// call membership service
	err = h.memberships.AddMembership(r.Context(), req.UserID, roleID)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	// return nothing (success)
	w.WriteHeader(http.StatusNoContent)
}
