package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"backend/internal/repository"
	"backend/internal/service"

	"github.com/google/uuid"
)

// This file mainly tests handler-level functions, it does not
// test service and repository logic.
// It ensures that:
//  - bad input gets a 400 without reaching the service
//  - each service error becomes the right status
//  - membership IDs aren't swapped

// these fakes stand in for the real service. It returns whatever the test
// case sets and records what the handler passed in, so the test runs without
// Postgres or SpiceDB.
type fakeTeams struct {
	team repository.Team
	err  error

	called   bool
	gotOrgID uuid.UUID
	gotName  string

	// for ListUserTeams
	teams     []repository.Team
	gotUserID uuid.UUID

	// for AddSubteam
	gotParentID uuid.UUID
}

type fakeRole struct {
	role      repository.Role
	err       error
	called    bool
	gotName   string
	gotTeamID uuid.UUID
}

type fakeMemberships struct {
	err error

	called    bool
	gotUserID uuid.UUID
	gotRoleID uuid.UUID
}

// Fake service logic records what it was called with and returns
// what the test needs.
func (f *fakeRole) AddRole(
	_ context.Context, teamID uuid.UUID, name string,
) (repository.Role, error) {
	f.called, f.gotTeamID, f.gotName = true, teamID, name
	return f.role, f.err
}

func (f *fakeTeams) AddTeam(
	_ context.Context, orgID uuid.UUID, name string,
) (repository.Team, error) {
	f.called, f.gotOrgID, f.gotName = true, orgID, name
	return f.team, f.err
}

func (f *fakeTeams) AddSubteam(
	_ context.Context, parentID uuid.UUID, name string,
) (repository.Team, error) {
	f.called, f.gotParentID, f.gotName = true, parentID, name
	return f.team, f.err
}

func (f *fakeTeams) ListUserTeams(
	_ context.Context, userID uuid.UUID,
) ([]repository.Team, error) {
	f.called, f.gotUserID = true, userID
	return f.teams, f.err
}

func (f *fakeMemberships) AddMembership(
	_ context.Context, userID, roleID uuid.UUID,
) error {
	f.called, f.gotUserID, f.gotRoleID = true, userID, roleID
	return f.err
}

// serve sends req through Routes, so tests also check the URL and that the
// {names} in the route match what the handler reads. Resources a test doesn't
// use can be nil.
func serve(
	req *http.Request, teams TeamService, roles RoleService, members MembershipService,
) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	Routes(
		NewTeamHandler(teams), NewRoleHandler(roles), NewMembershipHandler(members),
	).ServeHTTP(rec, req)
	return rec
}

func TestCreateRole(t *testing.T) {
	teamID := uuid.New()
	roleID := uuid.New()
	team := teamID.String()
	const roleName = "WarchestDepartmentLead"
	body := `{"name":"` + roleName + `"}`
	noName := `{"name":""}`
	errUnknown := errors.New("spicedb unreachable")

	// test cases and structure
	tests := []struct {
		name   string
		teamID string // value of team id in path
		body   string
		svcErr error // what the service returns
		want   int   // HTTP status
	}{
		{"created", team, body, nil, http.StatusCreated},
		{"invalid team_id", "random", body, nil, http.StatusBadRequest},
		{"nil team_id", uuid.Nil.String(), body, nil, http.StatusBadRequest},
		{"invalid json", team, `{`, nil, http.StatusBadRequest},
		{"empty name", team, noName, service.ErrEmptyName, http.StatusBadRequest},
		{"team not found", team, body, repository.ErrTeamNotFound, http.StatusNotFound},
		{"org archived", team, body, service.ErrOrgArchived, http.StatusConflict},
		{"team archived", team, body, service.ErrTeamArchived, http.StatusConflict},
		{"unexpected error", team, body, errUnknown, http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			//mimics fake role service
			fake := &fakeRole{role: repository.Role{ID: roleID, Name: roleName}}
			fake.err = tc.svcErr

			url := "/api/teams/" + tc.teamID + "/roles"
			req := httptest.NewRequest(http.MethodPost, url, strings.NewReader(tc.body))
			rec := serve(req, nil, fake, nil)

			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tc.want, rec.Body)
			}

			// bad input rejected before service is called
			if tc.svcErr == nil && tc.want == http.StatusBadRequest && fake.called {
				t.Error("service was called for a request that should fail early")
			}

			if tc.want != http.StatusCreated {
				return
			}

			// Success case
			if fake.gotTeamID != teamID || fake.gotName != roleName {
				t.Errorf("service got (%s, %q), want (%s, %q)",
					fake.gotTeamID, fake.gotName, teamID, roleName)
			}
			var got roleResponse
			if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if got.ID != roleID || got.Name != roleName {
				t.Errorf("response = %+v, want id %s and name %s",
					got, roleID, roleName)
			}
		})
	}
}

// TestCreateTeam checks the status code createTeam sends for each outcome, and
// that a successful request passes the right org and name to the service.
func TestCreateTeam(t *testing.T) {
	orgID, teamID := uuid.New(), uuid.New()
	org := orgID.String()
	body := `{"name":"eng"}`
	noName := `{"name":""}`
	errUnknown := errors.New("spicedb unreachable")

	tests := []struct {
		name   string
		orgID  string
		body   string
		svcErr error
		want   int
	}{
		{"created", org, body, nil, http.StatusCreated},
		{"invalid org_id", "not-a-uuid", body, nil, http.StatusBadRequest},
		{"nil org_id", uuid.Nil.String(), body, nil, http.StatusBadRequest},
		{"bad json", org, `{`, nil, http.StatusBadRequest},
		{"empty name", org, noName, service.ErrEmptyName, http.StatusBadRequest},
		{"org not found", org, body, repository.ErrOrgNotFound, http.StatusNotFound},
		{"org archived", org, body, service.ErrOrgArchived, http.StatusConflict},
		{"unexpected error", org, body, errUnknown, http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// mimics fake team service
			fake := &fakeTeams{team: repository.Team{ID: teamID, Name: "eng"}}
			fake.err = tc.svcErr

			url := "/api/orgs/" + tc.orgID + "/teams"
			req := httptest.NewRequest(http.MethodPost, url, strings.NewReader(tc.body))
			rec := serve(req, fake, nil, nil)

			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tc.want, rec.Body)
			}

			// bad input rejected before service is called
			if tc.svcErr == nil && tc.want == http.StatusBadRequest && fake.called {
				t.Error("service was called for a request that should fail early")
			}
			if tc.want != http.StatusCreated {
				return
			}

			// Success case
			if fake.gotOrgID != orgID || fake.gotName != "eng" {
				t.Errorf("service got (%s, %q), want (%s, %q)",
					fake.gotOrgID, fake.gotName, orgID, "eng")
			}

			var got teamResponse
			if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if got.ID != teamID || got.Name != "eng" {
				t.Errorf("response = %+v, want id %s and name eng", got, teamID)
			}
		})
	}
}

func TestCreateMembership(t *testing.T) {
	roleID, userID := uuid.New(), uuid.New()
	role := roleID.String()
	body := `{"user_id":"` + userID.String() + `"}`
	nilUser := `{"user_id":"` + uuid.Nil.String() + `"}`
	errUnknown := errors.New("spicedb unreachable")

	tests := []struct {
		name   string
		roleID string
		body   string
		svcErr error
		want   int
	}{
		{"added", role, body, nil, http.StatusNoContent},
		{"invalid role_id", "not-a-uuid", body, nil, http.StatusBadRequest},
		{"nil role_id", uuid.Nil.String(), body, nil, http.StatusBadRequest},
		{"bad json", role, `{`, nil, http.StatusBadRequest},
		{"missing user_id", role, `{}`, nil, http.StatusBadRequest},
		{"nil user_id", role, nilUser, nil, http.StatusBadRequest},
		{"invalid user_id", role, `{"user_id":"nope"}`, nil, http.StatusBadRequest},
		{"role not found", role, body, repository.ErrRoleNotFound, http.StatusNotFound},
		{"role archived", role, body, service.ErrRoleArchived, http.StatusConflict},
		// the user already holds this role
		{"duplicate", role, body, repository.ErrAlreadyMember, http.StatusConflict},
		{"unexpected error", role, body, errUnknown, http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeMemberships{err: tc.svcErr}

			url := "/api/roles/" + tc.roleID + "/holders"
			req := httptest.NewRequest(http.MethodPost, url, strings.NewReader(tc.body))
			rec := serve(req, nil, nil, fake)

			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tc.want, rec.Body)
			}

			// bad input rejected before the service is called
			if tc.svcErr == nil && tc.want == http.StatusBadRequest && fake.called {
				t.Error("service was called for a request that should fail early")
			}
			if tc.want != http.StatusNoContent {
				return
			}

			// On success the IDs must reach the service the right way:
			// AddMembership takes the user first, then the role
			if fake.gotUserID != userID || fake.gotRoleID != roleID {
				t.Errorf("service got (user %s, role %s), want (user %s, role %s)",
					fake.gotUserID, fake.gotRoleID, userID, roleID)
			}
			if rec.Body.Len() != 0 {
				t.Errorf("204 response has a body: %s", rec.Body)
			}
		})
	}
}

// TestListUserTeams checks bad user ids are rejected before the service, that
// no teams encodes as [] rather than null, and that teams come back in the
// order the service gave them.
func TestListUserTeams(t *testing.T) {
	userID := uuid.New()
	alpha := repository.Team{ID: uuid.New(), Name: "alpha"}
	bravo := repository.Team{ID: uuid.New(), Name: "bravo"}
	user := userID.String()
	twoTeams, noTeams := []repository.Team{alpha, bravo}, []repository.Team{}
	errUnknown := errors.New("spicedb unreachable")

	tests := []struct {
		name     string
		userID   string
		teams    []repository.Team
		svcErr   error
		want     int
		wantBody string
	}{
		{"two teams", user, twoTeams, nil, http.StatusOK, ""},
		{"no teams", user, noTeams, nil, http.StatusOK, `{"teams":[]}` + "\n"},
		{"invalid user_id", "not-a-uuid", nil, nil, http.StatusBadRequest, ""},
		{"nil user_id", uuid.Nil.String(), nil, nil, http.StatusBadRequest, ""},
		{"unexpected error", user, nil, errUnknown, http.StatusInternalServerError, ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeTeams{teams: tc.teams, err: tc.svcErr}

			url := "/api/users/" + tc.userID + "/teams"
			req := httptest.NewRequest(http.MethodGet, url, nil)
			rec := serve(req, fake, nil, nil)

			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tc.want, rec.Body)
			}
			if tc.want == http.StatusBadRequest && fake.called {
				t.Error("service was called for a request that should fail early")
			}
			if tc.want != http.StatusOK {
				return
			}
			if fake.gotUserID != userID {
				t.Errorf("service got user %s, want %s", fake.gotUserID, userID)
			}
			if tc.wantBody != "" {
				if rec.Body.String() != tc.wantBody {
					t.Errorf("body = %q, want %q", rec.Body.String(), tc.wantBody)
				}
				return
			}

			var got listTeamsResponse
			if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if len(got.Teams) != 2 ||
				got.Teams[0] != (teamResponse{ID: alpha.ID, Name: alpha.Name}) ||
				got.Teams[1] != (teamResponse{ID: bravo.ID, Name: bravo.Name}) {
				t.Errorf("teams = %+v, want [alpha bravo] in that order", got.Teams)
			}
		})
	}
}

// TestCreateSubteam checks the status code createSubteam sends for each
// outcome, and that the parent team and name reach the service.
func TestCreateSubteam(t *testing.T) {
	parentID, teamID := uuid.New(), uuid.New()
	parent := parentID.String()
	body := `{"name":"socials"}`
	noName := `{"name":""}`
	errNotFound := repository.ErrTeamNotFound
	errUnknown := errors.New("spicedb unreachable")

	tests := []struct {
		name     string
		parentID string
		body     string
		svcErr   error
		want     int
	}{
		{"created", parent, body, nil, http.StatusCreated},
		{"invalid team_id", "not-a-uuid", body, nil, http.StatusBadRequest},
		{"nil team_id", uuid.Nil.String(), body, nil, http.StatusBadRequest},
		{"bad json", parent, `{`, nil, http.StatusBadRequest},
		{"empty name", parent, noName, service.ErrEmptyName, http.StatusBadRequest},
		{"parent not found", parent, body, errNotFound, http.StatusNotFound},
		{"parent archived", parent, body, service.ErrTeamArchived, http.StatusConflict},
		{"org archived", parent, body, service.ErrOrgArchived, http.StatusConflict},
		{"unexpected error", parent, body, errUnknown, http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeTeams{team: repository.Team{ID: teamID, Name: "socials"}}
			fake.err = tc.svcErr

			url := "/api/teams/" + tc.parentID + "/subteams"
			req := httptest.NewRequest(http.MethodPost, url, strings.NewReader(tc.body))
			rec := serve(req, fake, nil, nil)

			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tc.want, rec.Body)
			}
			// bad input rejected before service is called
			if tc.svcErr == nil && tc.want == http.StatusBadRequest && fake.called {
				t.Error("service was called for a request that should fail early")
			}
			if tc.want != http.StatusCreated {
				return
			}

			// Success case
			if fake.gotParentID != parentID || fake.gotName != "socials" {
				t.Errorf("service got (%s, %q), want (%s, %q)",
					fake.gotParentID, fake.gotName, parentID, "socials")
			}
			var got teamResponse
			if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if got.ID != teamID || got.Name != "socials" {
				t.Errorf("response = %+v, want id %s and name socials", got, teamID)
			}
		})
	}
}
