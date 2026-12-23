package service

import (
	"context"
	"errors"
	"testing"

	"backend/internal/repository"

	"github.com/google/uuid"
)

// fakeArchives stands in for SpiceDB archive checks: ids in the set are
// archived (directly or inherited; the service can't tell and shouldn't care).
type fakeArchives struct {
	archived map[uuid.UUID]bool
	err      error
}

func (f *fakeArchives) OrgArchived(_ context.Context, id uuid.UUID) (bool, error) {
	return f.archived[id], f.err
}
func (f *fakeArchives) TeamArchived(_ context.Context, id uuid.UUID) (bool, error) {
	return f.archived[id], f.err
}
func (f *fakeArchives) RoleArchived(_ context.Context, id uuid.UUID) (bool, error) {
	return f.archived[id], f.err
}

// existsTeams/existsRoles/existsOrgs: postgres rows exist and carry no archive
// state, so a refusal can only come from Archives.
type existsTeams struct{ TeamRepository }

func (existsTeams) Get(_ context.Context, id uuid.UUID) (repository.Team, error) {
	return repository.Team{ID: id}, nil
}

type existsRoles struct{ RoleRepository }

func (existsRoles) Get(_ context.Context, id uuid.UUID) (repository.Role, error) {
	return repository.Role{ID: id}, nil
}

type existsOrgs struct{}

func (existsOrgs) Get(_ context.Context, id uuid.UUID) (repository.Org, error) {
	return repository.Org{ID: id}, nil
}

type missingTeams struct{ TeamRepository }

func (missingTeams) Get(context.Context, uuid.UUID) (repository.Team, error) {
	return repository.Team{}, repository.ErrTeamNotFound
}

// The cases from the review: archiving an org or parent team makes SpiceDB
// report the team (and its roles) archived, even though their postgres rows
// were never touched. Each write must refuse before touching either store.

func TestAddRole_RefusesInheritedArchivedTeam(t *testing.T) {
	teamID := uuid.New()
	svc := NewRoleService(existsTeams{}, nil, nil,
		&fakeArchives{archived: map[uuid.UUID]bool{teamID: true}})

	_, err := svc.AddRole(context.Background(), teamID, "Treasurer")
	if !errors.Is(err, ErrTeamArchived) {
		t.Errorf("err = %v, want ErrTeamArchived", err)
	}
}

func TestAddMembership_RefusesInheritedArchivedRole(t *testing.T) {
	roleID := uuid.New()
	svc := NewMembershipService(existsRoles{}, nil,
		&fakeArchives{archived: map[uuid.UUID]bool{roleID: true}})

	err := svc.AddMembership(context.Background(), uuid.New(), roleID)
	if !errors.Is(err, ErrRoleArchived) {
		t.Errorf("err = %v, want ErrRoleArchived", err)
	}
}

func TestAddSubteam_RefusesArchivedParent(t *testing.T) {
	parentID := uuid.New()
	svc := NewTeamService(existsOrgs{}, existsTeams{}, nil,
		&fakeArchives{archived: map[uuid.UUID]bool{parentID: true}})

	_, err := svc.AddSubteam(context.Background(), parentID, "Socials")
	if !errors.Is(err, ErrTeamArchived) {
		t.Errorf("err = %v, want ErrTeamArchived", err)
	}
}

func TestAddTeam_RefusesArchivedOrg(t *testing.T) {
	orgID := uuid.New()
	svc := NewTeamService(existsOrgs{}, nil, nil,
		&fakeArchives{archived: map[uuid.UUID]bool{orgID: true}})

	_, err := svc.AddTeam(context.Background(), orgID, "Projects")
	if !errors.Is(err, ErrOrgArchived) {
		t.Errorf("err = %v, want ErrOrgArchived", err)
	}
}

// Existence still comes from postgres: a missing team is a 404, and SpiceDB
// isn't asked about it.
func TestAddRole_MissingTeamIsNotFound(t *testing.T) {
	archives := &fakeArchives{err: errors.New("spicedb should not be called")}
	svc := NewRoleService(missingTeams{}, nil, nil, archives)

	_, err := svc.AddRole(context.Background(), uuid.New(), "Treasurer")
	if !errors.Is(err, repository.ErrTeamNotFound) {
		t.Errorf("err = %v, want ErrTeamNotFound", err)
	}
}

func TestAddMembership_ArchiveCheckErrorIsReturned(t *testing.T) {
	spiceErr := errors.New("spicedb down")
	svc := NewMembershipService(existsRoles{}, nil, &fakeArchives{err: spiceErr})

	err := svc.AddMembership(context.Background(), uuid.New(), uuid.New())
	if !errors.Is(err, spiceErr) {
		t.Errorf("err = %v, want %v", err, spiceErr)
	}
}
