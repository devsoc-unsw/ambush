package service

import (
	"context"
	"errors"
	"testing"

	"backend/internal/repository"

	"github.com/google/uuid"
)

// fakeTeamRelations stands in for SpiceDB. Only TeamsOf is used here.
type fakeTeamRelations struct {
	TeamRelations // nil: any other method panics, flagging an unexpected call
	teamIDs       []uuid.UUID
	err           error
}

func (f *fakeTeamRelations) TeamsOf(context.Context, uuid.UUID) ([]uuid.UUID, error) {
	return f.teamIDs, f.err
}

// fakeTeamRepo stands in for postgres. Only List is used here.
type fakeTeamRepo struct {
	TeamRepository // nil: any other method panics
	teams          []repository.Team
	err            error
	listCalled     bool
	gotIDs         []uuid.UUID
}

func (f *fakeTeamRepo) List(
	_ context.Context, ids []uuid.UUID,
) ([]repository.Team, error) {
	f.listCalled = true
	f.gotIDs = ids
	return f.teams, f.err
}

func TestListUserTeams_LooksUpSpiceDBIDsInPostgres(t *testing.T) {
	ids := []uuid.UUID{uuid.New(), uuid.New()}
	want := []repository.Team{{ID: ids[1], Name: "Alpha"}, {ID: ids[0], Name: "Bravo"}}
	links := &fakeTeamRelations{teamIDs: ids}
	teams := &fakeTeamRepo{teams: want}
	svc := NewTeamService(nil, teams, links, nil)

	got, err := svc.ListUserTeams(context.Background(), uuid.New())
	if err != nil {
		t.Fatalf("ListUserTeams: %v", err)
	}

	if len(teams.gotIDs) != len(ids) ||
		teams.gotIDs[0] != ids[0] || teams.gotIDs[1] != ids[1] {
		t.Errorf("postgres got ids %v, want %v", teams.gotIDs, ids)
	}
	// postgres decides the order (by name); the service must not reorder
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestListUserTeams_NoTeamsSkipsPostgres(t *testing.T) {
	links := &fakeTeamRelations{teamIDs: nil}
	teams := &fakeTeamRepo{}
	svc := NewTeamService(nil, teams, links, nil)

	got, err := svc.ListUserTeams(context.Background(), uuid.New())
	if err != nil {
		t.Fatalf("ListUserTeams: %v", err)
	}
	if teams.listCalled {
		t.Error("postgres was queried for an empty id list")
	}
	// non-nil, so the HTTP API encodes {"teams": []} rather than null
	if got == nil || len(got) != 0 {
		t.Errorf("got %#v, want an empty non-nil slice", got)
	}
}

func TestListUserTeams_SpiceDBError(t *testing.T) {
	spiceErr := errors.New("spicedb down")
	teams := &fakeTeamRepo{}
	svc := NewTeamService(nil, teams, &fakeTeamRelations{err: spiceErr}, nil)

	_, err := svc.ListUserTeams(context.Background(), uuid.New())
	if !errors.Is(err, spiceErr) {
		t.Errorf("err = %v, want %v", err, spiceErr)
	}
	if teams.listCalled {
		t.Error("postgres was queried after spicedb failed")
	}
}

func TestListUserTeams_PostgresError(t *testing.T) {
	pgErr := errors.New("postgres down")
	svc := NewTeamService(
		nil,
		&fakeTeamRepo{err: pgErr},
		&fakeTeamRelations{teamIDs: []uuid.UUID{uuid.New()}},
		nil,
	)

	_, err := svc.ListUserTeams(context.Background(), uuid.New())
	if !errors.Is(err, pgErr) {
		t.Errorf("err = %v, want %v", err, pgErr)
	}
}
