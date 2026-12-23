package service

import (
	"context"
	"errors"
	"testing"

	"backend/internal/repository"

	"github.com/google/uuid"
)

// This file covers writes that get past the checks: the right IDs reach
// SpiceDB, and the postgres row is deleted again if the SpiceDB write fails.

// rowStore records the postgres rows a service creates and deletes.
type rowStore struct {
	createErr error
	deleteErr error

	createdID    uuid.UUID
	createdName  string
	createCalled bool
	deletedIDs   []uuid.UUID
	deleteCtxErr error // ctx.Err() as Delete saw it
}

func (r *rowStore) create(id uuid.UUID, name string) error {
	r.createCalled, r.createdID, r.createdName = true, id, name
	return r.createErr
}

func (r *rowStore) Delete(ctx context.Context, id uuid.UUID) error {
	r.deletedIDs = append(r.deletedIDs, id)
	r.deleteCtxErr = ctx.Err()
	return r.deleteErr
}

// teamRows and roleRows are postgres repositories where every Get succeeds.
type teamRows struct {
	existsTeams
	*rowStore
}

func (r teamRows) Create(
	_ context.Context, id uuid.UUID, name string,
) (repository.Team, error) {
	return repository.Team{ID: id, Name: name}, r.create(id, name)
}

func (r teamRows) Delete(ctx context.Context, id uuid.UUID) error {
	return r.rowStore.Delete(ctx, id)
}

type roleRows struct {
	existsRoles
	*rowStore
}

func (r roleRows) Create(
	_ context.Context, id uuid.UUID, name string,
) (repository.Role, error) {
	return repository.Role{ID: id, Name: name}, r.create(id, name)
}

func (r roleRows) Delete(ctx context.Context, id uuid.UUID) error {
	return r.rowStore.Delete(ctx, id)
}

// link is one SpiceDB write. Comparing whole links catches swapped IDs.
type link struct {
	kind             string
	id, org, parent  uuid.UUID
	team, role, user uuid.UUID
}

// recordLinks stands in for the SpiceDB writes. onWrite, if set, runs during
// each write, so a test can cancel the request partway through.
type recordLinks struct {
	TeamRelations // nil: TeamsOf panics, flagging an unexpected call
	orgID         uuid.UUID
	orgErr        error
	err           error
	onWrite       func()
	got           []link
}

func (r *recordLinks) write(l link) error {
	r.got = append(r.got, l)
	if r.onWrite != nil {
		r.onWrite()
	}
	return r.err
}

func (r *recordLinks) OrgOf(context.Context, uuid.UUID) (uuid.UUID, error) {
	return r.orgID, r.orgErr
}

func (r *recordLinks) LinkOrg(_ context.Context, teamID, orgID uuid.UUID) error {
	return r.write(link{kind: "org", id: teamID, org: orgID})
}

func (r *recordLinks) LinkSubteam(
	_ context.Context, teamID, orgID, parentID uuid.UUID,
) error {
	return r.write(link{kind: "subteam", id: teamID, org: orgID, parent: parentID})
}

func (r *recordLinks) LinkTeam(_ context.Context, roleID, teamID uuid.UUID) error {
	return r.write(link{kind: "role", id: roleID, team: teamID})
}

func (r *recordLinks) AddHolder(_ context.Context, roleID, userID uuid.UUID) error {
	return r.write(link{kind: "holder", role: roleID, user: userID})
}

// creator is one of the three service methods that write to both stores.
type creator struct {
	name string
	// call runs the method and returns the created row's id and name
	call func(
		context.Context, *rowStore, *recordLinks, string,
	) (uuid.UUID, string, error)
	// want is the link expected for a row with the given id
	want func(id uuid.UUID) link
}

func creators() (orgID uuid.UUID, all []creator) {
	orgID = uuid.New()
	parentID, teamID := uuid.New(), uuid.New()
	noArchives := &fakeArchives{}

	return orgID, []creator{
		{
			name: "AddTeam",
			call: func(
				ctx context.Context, rows *rowStore, links *recordLinks, name string,
			) (uuid.UUID, string, error) {
				svc := NewTeamService(
					existsOrgs{}, teamRows{rowStore: rows}, links, noArchives,
				)
				team, err := svc.AddTeam(ctx, orgID, name)
				return team.ID, team.Name, err
			},
			want: func(id uuid.UUID) link {
				return link{kind: "org", id: id, org: orgID}
			},
		},
		{
			name: "AddSubteam",
			call: func(
				ctx context.Context, rows *rowStore, links *recordLinks, name string,
			) (uuid.UUID, string, error) {
				svc := NewTeamService(
					existsOrgs{}, teamRows{rowStore: rows}, links, noArchives,
				)
				team, err := svc.AddSubteam(ctx, parentID, name)
				return team.ID, team.Name, err
			},
			// the org is the parent's, read from SpiceDB
			want: func(id uuid.UUID) link {
				return link{kind: "subteam", id: id, org: orgID, parent: parentID}
			},
		},
		{
			name: "AddRole",
			call: func(
				ctx context.Context, rows *rowStore, links *recordLinks, name string,
			) (uuid.UUID, string, error) {
				svc := NewRoleService(
					existsTeams{}, roleRows{rowStore: rows}, links, noArchives,
				)
				role, err := svc.AddRole(ctx, teamID, name)
				return role.ID, role.Name, err
			},
			want: func(id uuid.UUID) link {
				return link{kind: "role", id: id, team: teamID}
			},
		},
	}
}

func TestCreate_WritesRowThenLink(t *testing.T) {
	orgID, all := creators()
	for _, c := range all {
		t.Run(c.name, func(t *testing.T) {
			rows, links := &rowStore{}, &recordLinks{orgID: orgID}

			id, name, err := c.call(context.Background(), rows, links, "  Socials ")
			if err != nil {
				t.Fatalf("%s: %v", c.name, err)
			}
			if id == uuid.Nil || id != rows.createdID {
				t.Errorf("returned id %s, postgres row has %s", id, rows.createdID)
			}
			// the name is trimmed before it is stored
			if name != "Socials" || rows.createdName != "Socials" {
				t.Errorf("returned name %q, stored %q, want %q",
					name, rows.createdName, "Socials")
			}
			if len(links.got) != 1 || links.got[0] != c.want(id) {
				t.Errorf("spicedb got %+v, want [%+v]", links.got, c.want(id))
			}
			if len(rows.deletedIDs) != 0 {
				t.Errorf("deleted %v after a successful write", rows.deletedIDs)
			}
		})
	}
}

func TestCreate_BlankNameWritesNothing(t *testing.T) {
	orgID, all := creators()
	for _, c := range all {
		t.Run(c.name, func(t *testing.T) {
			rows, links := &rowStore{}, &recordLinks{orgID: orgID}

			_, _, err := c.call(context.Background(), rows, links, " \t ")
			if !errors.Is(err, ErrEmptyName) {
				t.Errorf("err = %v, want ErrEmptyName", err)
			}
			if rows.createCalled || len(links.got) != 0 {
				t.Error("wrote to a store for a blank name")
			}
		})
	}
}

func TestCreate_PostgresErrorSkipsSpiceDB(t *testing.T) {
	orgID, all := creators()
	pgErr := errors.New("postgres down")
	for _, c := range all {
		t.Run(c.name, func(t *testing.T) {
			rows, links := &rowStore{createErr: pgErr}, &recordLinks{orgID: orgID}

			_, _, err := c.call(context.Background(), rows, links, "Socials")
			if !errors.Is(err, pgErr) {
				t.Errorf("err = %v, want %v", err, pgErr)
			}
			if len(links.got) != 0 {
				t.Errorf("spicedb was written after postgres failed: %+v", links.got)
			}
		})
	}
}

func TestCreate_LinkErrorDeletesRow(t *testing.T) {
	orgID, all := creators()
	spiceErr := errors.New("spicedb down")
	for _, c := range all {
		t.Run(c.name, func(t *testing.T) {
			// The request is cancelled during the SpiceDB write, which may be
			// why it failed. The delete must still get a usable context.
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			rows := &rowStore{}
			links := &recordLinks{orgID: orgID, err: spiceErr, onWrite: cancel}

			id, _, err := c.call(ctx, rows, links, "Socials")
			if !errors.Is(err, spiceErr) {
				t.Errorf("err = %v, want %v", err, spiceErr)
			}
			if id != uuid.Nil {
				t.Errorf("returned id %s for a row that was rolled back", id)
			}
			if len(rows.deletedIDs) != 1 || rows.deletedIDs[0] != rows.createdID {
				t.Errorf("deleted %v, want [%s]", rows.deletedIDs, rows.createdID)
			}
			if rows.deleteCtxErr != nil {
				t.Errorf("delete ran with a dead context: %v", rows.deleteCtxErr)
			}
		})
	}
}

// If the delete fails too, both errors are reported: the row is now orphaned,
// and the original cause must not be lost.
func TestCreate_FailedRollbackReportsBothErrors(t *testing.T) {
	orgID, all := creators()
	spiceErr, pgErr := errors.New("spicedb down"), errors.New("postgres down")
	for _, c := range all {
		t.Run(c.name, func(t *testing.T) {
			rows := &rowStore{deleteErr: pgErr}
			links := &recordLinks{orgID: orgID, err: spiceErr}

			_, _, err := c.call(context.Background(), rows, links, "Socials")
			if !errors.Is(err, spiceErr) || !errors.Is(err, pgErr) {
				t.Errorf("err = %v, want both %v and %v", err, spiceErr, pgErr)
			}
		})
	}
}

func TestAddSubteam_OrgLookupErrorWritesNothing(t *testing.T) {
	spiceErr := errors.New("spicedb down")
	rows, links := &rowStore{}, &recordLinks{orgErr: spiceErr}
	svc := NewTeamService(
		existsOrgs{}, teamRows{rowStore: rows}, links, &fakeArchives{},
	)

	_, err := svc.AddSubteam(context.Background(), uuid.New(), "Socials")
	if !errors.Is(err, spiceErr) {
		t.Errorf("err = %v, want %v", err, spiceErr)
	}
	if rows.createCalled {
		t.Error("team was created without knowing its org")
	}
}

func TestAddMembership_AddsHolder(t *testing.T) {
	userID, roleID := uuid.New(), uuid.New()
	links := &recordLinks{}
	svc := NewMembershipService(existsRoles{}, links, &fakeArchives{})

	if err := svc.AddMembership(context.Background(), userID, roleID); err != nil {
		t.Fatalf("AddMembership: %v", err)
	}
	// AddMembership takes the user first, AddHolder takes the role first
	want := link{kind: "holder", role: roleID, user: userID}
	if len(links.got) != 1 || links.got[0] != want {
		t.Errorf("spicedb got %+v, want [%+v]", links.got, want)
	}
}

func TestAddMembership_AlreadyMemberIsReturned(t *testing.T) {
	links := &recordLinks{err: repository.ErrAlreadyMember}
	svc := NewMembershipService(existsRoles{}, links, &fakeArchives{})

	err := svc.AddMembership(context.Background(), uuid.New(), uuid.New())
	if !errors.Is(err, repository.ErrAlreadyMember) {
		t.Errorf("err = %v, want ErrAlreadyMember", err)
	}
}
