package service

import (
	"context"
	"strings"

	"backend/internal/repository"

	"github.com/google/uuid"
)

type RoleService struct {
	teams    TeamRepository
	roles    RoleRepository
	links    RoleRelations
	archives Archives
}

func NewRoleService(
	teams TeamRepository, roles RoleRepository, links RoleRelations, archives Archives,
) *RoleService {
	return &RoleService{teams: teams, roles: roles, links: links, archives: archives}
}

// AddRole creates a role in teamID: the postgres row first, then role#team and
// team#role in SpiceDB. If the SpiceDB write fails, the row is deleted again.
func (s *RoleService) AddRole(
	ctx context.Context, teamID uuid.UUID, name string,
) (repository.Role, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return repository.Role{}, ErrEmptyName
	}

	if _, err := s.teams.Get(ctx, teamID); err != nil {
		return repository.Role{}, err
	}
	// Includes an archived org or parent team.
	archived, err := s.archives.TeamArchived(ctx, teamID)
	if err != nil {
		return repository.Role{}, err
	}
	if archived {
		return repository.Role{}, ErrTeamArchived
	}

	role, err := s.roles.Create(ctx, uuid.New(), name)
	if err != nil {
		return repository.Role{}, err
	}

	if err := s.links.LinkTeam(ctx, role.ID, teamID); err != nil {
		return repository.Role{}, rollback(ctx, err, func(ctx context.Context) error {
			return s.roles.Delete(ctx, role.ID)
		})
	}
	return role, nil
}
