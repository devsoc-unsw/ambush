package httpapi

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

// createSubteam handles POST /api/teams/{team_id}/subteams by creating a new
// team under team_id, returning the new team's id and name. The org comes from
// the parent team, so the request doesn't include one.
func (h *TeamHandler) createSubteam(w http.ResponseWriter, r *http.Request) {
	// takes the parent's team_id from /api/teams/{team_id}/subteams
	parentID, ok := httpx.PathUUID(r, "team_id")
	if !ok {
		httpx.WriteError(w, http.StatusBadRequest, "invalid team_id")
		return
	}

	var req createTeamRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}

	team, err := h.teams.AddSubteam(r.Context(), parentID, req.Name)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, teamResponse{ID: team.ID, Name: team.Name})
}

// response structure for a list of teams. Teams is never null, so a user
// with no teams gets {"teams": []}
type listTeamsResponse struct {
	Teams []teamResponse `json:"teams"`
}

// listUserTeams handles GET api/users/{user_id}/teams by returning the teams
// the user currently holds a role in. A user with no teams gets an empty
// list, not a 404: users live in Kratos, so ambush can't tell an unknown
// user from one with no roles.
func (h *TeamHandler) listUserTeams(w http.ResponseWriter, r *http.Request) {
	// takes user_id from api/users/{user_id}/teams
	userID, ok := httpx.PathUUID(r, "user_id")
	if !ok {
		httpx.WriteError(w, http.StatusBadRequest, "invalid user_id")
		return
	}

	teams, err := h.teams.ListUserTeams(r.Context(), userID)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	resp := listTeamsResponse{Teams: make([]teamResponse, len(teams))}
	for i, t := range teams {
		resp.Teams[i] = teamResponse{ID: t.ID, Name: t.Name}
	}
	httpx.WriteJSON(w, http.StatusOK, resp)
}
