package jerk

import "net/http"

// routes mapping each url to their handlers
// {names} that are passed to httpx.PathUUID must match
func Routes(h *Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/orgs/{org_id}/teams", h.createTeam)
	mux.HandleFunc("POST /api/teams/{team_id}/roles", h.createRole)
	mux.HandleFunc("POST /api/roles/{role_id}/holders", h.createMembership)
	return mux
}
