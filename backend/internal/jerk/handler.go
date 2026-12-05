package jerk

import (
	"backend/internal/repository"
	"context"

	"github.com/google/uuid"
)

type TeamAdder interface {
	AddTeam(ctx context.Context, orgID uuid.UUID, name string) (repository.Team, error)
}

type RoleAdder interface {
	AddRole(ctx context.Context, teamID uuid.UUID, name string) (repository.Role, error)
}

type MembershipAdder interface {
	AddMembership(ctx context.Context, userID, roleID uuid.UUID) error
}

type Handler struct {
	teams       TeamAdder
	roles       RoleAdder
	memberships MembershipAdder
}

func NewHandler(
	teams TeamAdder,
	roles RoleAdder,
	memberships MembershipAdder,
) *Handler {
	return &Handler{teams: teams, roles: roles, memberships: memberships}
}
