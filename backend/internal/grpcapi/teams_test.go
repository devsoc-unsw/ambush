package grpcapi

import (
	"context"
	"errors"
	"net"
	"testing"

	ambushv1 "backend/gen/ambush/v1"
	"backend/internal/repository"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

// fakeTeamLister records the user it was asked about and returns fixed
// results.
type fakeTeamLister struct {
	teams  []repository.Team
	err    error
	called bool
	gotID  uuid.UUID
}

func (f *fakeTeamLister) ListUserTeams(
	_ context.Context, userID uuid.UUID,
) ([]repository.Team, error) {
	f.called = true
	f.gotID = userID
	return f.teams, f.err
}

// newClient serves the controller over an in-memory connection, so the tests
// go through real gRPC encoding and status codes without opening a port.
func newClient(t *testing.T, lister TeamLister) ambushv1.TeamServiceClient {
	t.Helper()

	lis := bufconn.Listen(1 << 20)
	srv := grpc.NewServer()
	ambushv1.RegisterTeamServiceServer(srv, NewTeamController(lister))
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	return ambushv1.NewTeamServiceClient(conn)
}

func TestListUserTeams_ReturnsTeams(t *testing.T) {
	userID := uuid.New()
	a := repository.Team{ID: uuid.New(), Name: "Alpha"}
	b := repository.Team{ID: uuid.New(), Name: "Bravo"}
	fake := &fakeTeamLister{teams: []repository.Team{a, b}}

	resp, err := newClient(t, fake).ListUserTeams(
		context.Background(),
		&ambushv1.ListUserTeamsRequest{UserId: userID.String()},
	)
	if err != nil {
		t.Fatalf("ListUserTeams: %v", err)
	}

	if fake.gotID != userID {
		t.Errorf("service got user %s, want %s", fake.gotID, userID)
	}
	got := resp.GetTeams()
	if len(got) != 2 {
		t.Fatalf("got %d teams, want 2", len(got))
	}
	// order comes from the service and must be kept
	for i, want := range []repository.Team{a, b} {
		if got[i].GetId() != want.ID.String() || got[i].GetName() != want.Name {
			t.Errorf("team %d = {%s %s}, want {%s %s}",
				i, got[i].GetId(), got[i].GetName(), want.ID, want.Name)
		}
	}
}

func TestListUserTeams_NoTeamsIsEmptyNotError(t *testing.T) {
	fake := &fakeTeamLister{teams: []repository.Team{}}

	resp, err := newClient(t, fake).ListUserTeams(
		context.Background(),
		&ambushv1.ListUserTeamsRequest{UserId: uuid.NewString()},
	)
	if err != nil {
		t.Fatalf("ListUserTeams: %v", err)
	}
	if len(resp.GetTeams()) != 0 {
		t.Errorf("got %d teams, want 0", len(resp.GetTeams()))
	}
}

func TestListUserTeams_InvalidUserID(t *testing.T) {
	cases := map[string]string{
		"empty":    "",
		"not uuid": "not-a-uuid",
		"nil uuid": uuid.Nil.String(),
	}
	for name, userID := range cases {
		t.Run(name, func(t *testing.T) {
			fake := &fakeTeamLister{}

			_, err := newClient(t, fake).ListUserTeams(
				context.Background(),
				&ambushv1.ListUserTeamsRequest{UserId: userID},
			)
			if code := status.Code(err); code != codes.InvalidArgument {
				t.Errorf("code = %v, want InvalidArgument (err: %v)", code, err)
			}
			if fake.called {
				t.Error("service was called with an invalid user_id")
			}
		})
	}
}

func TestListUserTeams_ServiceErrorIsInternal(t *testing.T) {
	fake := &fakeTeamLister{err: errors.New("spicedb: connection refused")}

	_, err := newClient(t, fake).ListUserTeams(
		context.Background(),
		&ambushv1.ListUserTeamsRequest{UserId: uuid.NewString()},
	)
	st, _ := status.FromError(err)
	if st.Code() != codes.Internal {
		t.Fatalf("code = %v, want Internal (err: %v)", st.Code(), err)
	}
	// the underlying error must not leak to the caller
	if st.Message() != "internal error" {
		t.Errorf("message = %q, want %q", st.Message(), "internal error")
	}
}
