package krej

import (
	"backend/internal/httpx"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

// declared request structure for a team request for type safety
type createTeamRequest struct {
	Name string `json:"name"`
}

// declared response structure so types are checked at compile time
type teamResponse struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// createTeam handles POST api/orgs/{org_id}/teams by creating a new team
// for a specified org, returning the team id and name
func (h *TeamHandler) createTeam(w http.ResponseWriter, r *http.Request) {
	// takes org_id from api/orgs/{org_id}/teams
	orgID, ok := httpx.PathUUID(r, "org_id")
	if !ok {
		httpx.WriteError(w, http.StatusBadRequest, "invalid org_id")
		return
	}

	var req createTeamRequest
	// loads json content into req struct
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}

	// calls handler service
	team, err := h.teams.AddTeam(r.Context(), orgID, req.Name)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	// return success
	httpx.WriteJSON(w, http.StatusCreated, teamResponse{ID: team.ID, Name: team.Name})
}
