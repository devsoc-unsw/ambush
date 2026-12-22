// Package service holds the rules for changing orgs,
// teams and roles, and keeps Postgres and SpiceDB in sync.
package service

import (
	"context"

	"backend/internal/repository"

	"github.com/google/uuid"
)

// The service defines the interfaces it needs; the repositories satisfy them.

// Postgres (metadata).

type OrgRepository interface {
	Get(ctx context.Context, id uuid.UUID) (repository.Org, error)
}

type TeamRepository interface {
	Get(ctx context.Context, id uuid.UUID) (repository.Team, error)
	Create(ctx context.Context, id uuid.UUID, name string) (repository.Team, error)
	List(ctx context.Context, ids []uuid.UUID) ([]repository.Team, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type RoleRepository interface {
	Get(ctx context.Context, id uuid.UUID) (repository.Role, error)
	Create(ctx context.Context, id uuid.UUID, name string) (repository.Role, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// SpiceDB (relationships).

type TeamRelations interface {
	LinkOrg(ctx context.Context, teamID, orgID uuid.UUID) error
	LinkSubteam(ctx context.Context, teamID, orgID, parentID uuid.UUID) error
	OrgOf(ctx context.Context, teamID uuid.UUID) (uuid.UUID, error)
	TeamsOf(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error)
}

type RoleRelations interface {
	LinkTeam(ctx context.Context, roleID, teamID uuid.UUID) error
}

// Archives reads archive state from SpiceDB, which owns it. Each check
// includes archives inherited from an org or parent team.
type Archives interface {
	OrgArchived(ctx context.Context, id uuid.UUID) (bool, error)
	TeamArchived(ctx context.Context, id uuid.UUID) (bool, error)
	RoleArchived(ctx context.Context, id uuid.UUID) (bool, error)
}

type MembershipRepository interface {
	AddHolder(ctx context.Context, roleID, userID uuid.UUID) error
}
