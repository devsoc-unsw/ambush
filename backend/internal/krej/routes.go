package krej

import "net/http"

// Routes maps each URL to their handlers
// {names} that are passed to httpx.PathUUID must match
func Routes(
	teams *TeamHandler,
	roles *RoleHandler,
	membership *MembershipHandler,
) http.Handler {

	// Current route names for now, may be changed later
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/orgs/{org_id}/teams", teams.createTeam)
	mux.HandleFunc("POST /api/teams/{team_id}/roles", roles.createRole)
	mux.HandleFunc("POST /api/roles/{role_id}/holders", membership.createMembership)
	return mux
}
