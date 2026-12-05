package jerk

import (
	"backend/internal/httpx"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

type createTeamRequest struct {
	Name string `json:"name"`
}

type teamResponse struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

func (h *Handler) createTeam(w http.ResponseWriter, r *http.Request) {
	//Checks if orgs/{org_id}/teams is a valid uuid
	orgID, ok := httpx.PathUUID(r, "org_id")
	if !ok {
		httpx.WriteError(w, http.StatusBadRequest, "invalid org_id")
		return
	}

	var req createTeamRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}

	team, err := h.teams.AddTeam(r.Context(), orgID, req.Name)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, teamResponse{ID: team.ID, Name: team.Name})
}
