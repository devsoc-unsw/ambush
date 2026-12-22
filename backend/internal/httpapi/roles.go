package httpapi

import (
	"backend/internal/httpx"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

// declared request structure for a role request for type safety
type createRoleRequest struct {
	Name string `json:"name"`
}

// declared response structure so types are checked at compile time
type roleResponse struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// createRole handles POST /api/teams/{team_id}/roles by creating a new
// role for a specified team, returning the role id and name
func (h *RoleHandler) createRole(w http.ResponseWriter, r *http.Request) {
	//takes team_id from /api/teams/{team_id}/roles
	teamID, ok := httpx.PathUUID(r, "team_id")
	if !ok {
		httpx.WriteError(w, http.StatusBadRequest, "invalid team_id")
		return
	}

	var req createRoleRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}

	role, err := h.roles.AddRole(r.Context(), teamID, req.Name)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, roleResponse{ID: role.ID, Name: role.Name})
}
