// Package httpapi is ambush's HTTP API for managing teams, roles and role holders.
package httpapi

import (
	"backend/internal/repository"
	"context"

	"github.com/google/uuid"
)

// Service interface defines methods the handlers call
// main.go passes the real services while tests pass the fakes.
type TeamService interface {
	AddTeam(ctx context.Context, orgID uuid.UUID, name string) (repository.Team, error)
	AddSubteam(
		ctx context.Context, parentID uuid.UUID, name string,
	) (repository.Team, error)
	ListUserTeams(ctx context.Context, userID uuid.UUID) ([]repository.Team, error)
}

type RoleService interface {
	AddRole(ctx context.Context, teamID uuid.UUID, name string) (repository.Role, error)
}

type MembershipService interface {
	AddMembership(ctx context.Context, userID, roleID uuid.UUID) error
}

//	Handlers are separated by their resource so each one
//	only depends on their own service, that way a test only
//	has to supply a single fake for the handler being tested
//	and never has to fill in the other resources

// TeamHandler serves the team routes. It depends on TeamService, so a test
// can build one with a single fake.
type TeamHandler struct {
	teams TeamService
}

// NewTeamHandler returns a TeamHandler that calls teams.
func NewTeamHandler(teams TeamService) *TeamHandler {
	return &TeamHandler{teams: teams}
}

// RoleHandler serves the role routes. It depends on RoleService, so a test
// can build one with a single fake.
type RoleHandler struct {
	roles RoleService
}

// NewRoleHandler returns a RoleHandler that calls roles.
func NewRoleHandler(roles RoleService) *RoleHandler {
	return &RoleHandler{roles: roles}
}

// MembershipHandler serves the Membership routes. It depends on
// MembershipService, so a test can build one with a single fake.
type MembershipHandler struct {
	memberships MembershipService
}

// NewMembershipHandler returns a MembershipHandler that calls memberships.
func NewMembershipHandler(memberships MembershipService) *MembershipHandler {
	return &MembershipHandler{memberships: memberships}
}
