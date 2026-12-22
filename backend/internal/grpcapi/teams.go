// Package grpcapi translates between gRPC and the service layer. It serves
// only ListUserTeams; everything else is HTTP (internal/httpapi).
package grpcapi

import (
	"context"
	"log"

	ambushv1 "backend/gen/ambush/v1"
	"backend/internal/repository"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type TeamLister interface {
	ListUserTeams(ctx context.Context, userID uuid.UUID) ([]repository.Team, error)
}

type TeamController struct {
	ambushv1.UnimplementedTeamServiceServer
	teams TeamLister
}

func NewTeamController(teams TeamLister) *TeamController {
	return &TeamController{teams: teams}
}

func (c *TeamController) ListUserTeams(
	ctx context.Context, req *ambushv1.ListUserTeamsRequest,
) (*ambushv1.ListUserTeamsResponse, error) {
	userID, err := parseID("user_id", req.GetUserId())
	if err != nil {
		return nil, err
	}

	teams, err := c.teams.ListUserTeams(ctx, userID)
	if err != nil {
		log.Printf("list user teams: %v", err)
		return nil, status.Error(codes.Internal, "internal error")
	}

	resp := &ambushv1.ListUserTeamsResponse{
		Teams: make([]*ambushv1.Team, len(teams)),
	}
	for i, t := range teams {
		resp.Teams[i] = &ambushv1.Team{Id: t.ID.String(), Name: t.Name}
	}
	return resp, nil
}

// parseID parses a uuid field. uuid.Nil is rejected.
func parseID(field, value string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, status.Errorf(
			codes.InvalidArgument, "%s must be a uuid", field,
		)
	}
	return id, nil
}
