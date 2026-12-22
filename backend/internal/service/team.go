package service

import (
	"context"
	"strings"

	"backend/internal/repository"

	"github.com/google/uuid"
)

type TeamService struct {
	orgs     OrgRepository
	teams    TeamRepository
	links    TeamRelations
	archives Archives
}

func NewTeamService(
	orgs OrgRepository, teams TeamRepository, links TeamRelations, archives Archives,
) *TeamService {
	return &TeamService{orgs: orgs, teams: teams, links: links, archives: archives}
}

// AddTeam creates a top-level team in orgID.
func (s *TeamService) AddTeam(
	ctx context.Context, orgID uuid.UUID, name string,
) (repository.Team, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return repository.Team{}, ErrEmptyName
	}
	if err := s.checkOrg(ctx, orgID); err != nil {
		return repository.Team{}, err
	}
	return s.create(ctx, name, func(ctx context.Context, teamID uuid.UUID) error {
		return s.links.LinkOrg(ctx, teamID, orgID)
	})
}

// AddSubteam creates a team under parentID. The org comes from the parent, so
// a subteam can't end up in a different org to its parent.
func (s *TeamService) AddSubteam(
	ctx context.Context, parentID uuid.UUID, name string,
) (repository.Team, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return repository.Team{}, ErrEmptyName
	}

	if _, err := s.teams.Get(ctx, parentID); err != nil {
		return repository.Team{}, err
	}
	archived, err := s.archives.TeamArchived(ctx, parentID)
	if err != nil {
		return repository.Team{}, err
	}
	if archived {
		return repository.Team{}, ErrTeamArchived
	}

	orgID, err := s.links.OrgOf(ctx, parentID)
	if err != nil {
		return repository.Team{}, err
	}
	if err := s.checkOrg(ctx, orgID); err != nil {
		return repository.Team{}, err
	}

	return s.create(ctx, name, func(ctx context.Context, teamID uuid.UUID) error {
		return s.links.LinkSubteam(ctx, teamID, orgID, parentID)
	})
}

// ListUserTeams returns the teams userID belongs to, ordered by name. SpiceDB
// decides membership; postgres fills in the names. A user with no teams (or
// one ambush has never seen, since users live in Kratos) gets an empty list.
func (s *TeamService) ListUserTeams(
	ctx context.Context, userID uuid.UUID,
) ([]repository.Team, error) {
	ids, err := s.links.TeamsOf(ctx, userID)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return []repository.Team{}, nil
	}
	return s.teams.List(ctx, ids)
}

// checkOrg checks the org exists (postgres) and isn't archived (SpiceDB).
func (s *TeamService) checkOrg(ctx context.Context, orgID uuid.UUID) error {
	if _, err := s.orgs.Get(ctx, orgID); err != nil {
		return err
	}
	archived, err := s.archives.OrgArchived(ctx, orgID)
	if err != nil {
		return err
	}
	if archived {
		return ErrOrgArchived
	}
	return nil
}

// create writes the postgres row, then runs link to write the SpiceDB
// relationships. If link fails, the row is deleted again.
func (s *TeamService) create(
	ctx context.Context,
	name string,
	link func(ctx context.Context, teamID uuid.UUID) error,
) (repository.Team, error) {
	team, err := s.teams.Create(ctx, uuid.New(), name)
	if err != nil {
		return repository.Team{}, err
	}
	if err := link(ctx, team.ID); err != nil {
		return repository.Team{}, rollback(ctx, err, func(ctx context.Context) error {
			return s.teams.Delete(ctx, team.ID)
		})
	}
	return team, nil
}
