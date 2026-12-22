package spicedb

import (
	"context"
	"errors"
	"fmt"
	"io"

	v1 "github.com/authzed/authzed-go/proto/authzed/api/v1"
	"github.com/authzed/authzed-go/v1"
	"github.com/google/uuid"
)

type TeamRepo struct {
	c *authzed.Client
}

func NewTeamRepo(c *authzed.Client) *TeamRepo {
	return &TeamRepo{c: c}
}

// LinkOrg writes ambush/team:<teamID>#org@ambush/org:<orgID>.
func (r *TeamRepo) LinkOrg(ctx context.Context, teamID, orgID uuid.UUID) error {
	_, err := r.c.WriteRelationships(ctx, &v1.WriteRelationshipsRequest{
		Updates: []*v1.RelationshipUpdate{
			create(object(typeTeam, teamID), relOrg, object(typeOrg, orgID)),
		},
	})
	if err != nil {
		return fmt.Errorf("link team to org: %w", err)
	}
	return nil
}

// LinkSubteam writes team#org and team#parent in one call, so either both
// exist or neither does.
func (r *TeamRepo) LinkSubteam(
	ctx context.Context, teamID, orgID, parentID uuid.UUID,
) error {
	team := object(typeTeam, teamID)
	_, err := r.c.WriteRelationships(ctx, &v1.WriteRelationshipsRequest{
		Updates: []*v1.RelationshipUpdate{
			create(team, relOrg, object(typeOrg, orgID)),
			create(team, relParent, object(typeTeam, parentID)),
		},
	})
	if err != nil {
		return fmt.Errorf("link subteam: %w", err)
	}
	return nil
}

// OrgOf reads team#org. It reads fully consistent, since the team may have
// been created moments ago and a cached read could miss it.
func (r *TeamRepo) OrgOf(ctx context.Context, teamID uuid.UUID) (uuid.UUID, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	stream, err := r.c.ReadRelationships(ctx, &v1.ReadRelationshipsRequest{
		Consistency: &v1.Consistency{
			Requirement: &v1.Consistency_FullyConsistent{FullyConsistent: true},
		},
		RelationshipFilter: &v1.RelationshipFilter{
			ResourceType:       typeTeam,
			OptionalResourceId: teamID.String(),
			OptionalRelation:   relOrg,
		},
		OptionalLimit: 1,
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("read team org: %w", err)
	}

	resp, err := stream.Recv()
	if errors.Is(err, io.EOF) {
		return uuid.Nil, fmt.Errorf("team %s has no org in spicedb", teamID)
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("read team org: %w", err)
	}

	org := resp.GetRelationship().GetSubject().GetObject()
	orgID, err := uuid.Parse(org.GetObjectId())
	if err != nil {
		return uuid.Nil, fmt.Errorf("team %s org id: %w", teamID, err)
	}
	return orgID, nil
}

// TeamsOf returns the ids of every team where userID has the member
// permission, i.e. currently holds one of the team's roles. The schema leaves
// out archived roles and teams. Reads may be slightly stale (SpiceDB's default
// consistency), which is fine for a read-only lookup.
func (r *TeamRepo) TeamsOf(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	stream, err := r.c.LookupResources(ctx, &v1.LookupResourcesRequest{
		ResourceObjectType: typeTeam,
		Permission:         permMember,
		Subject:            &v1.SubjectReference{Object: object(typeUser, userID)},
	})
	if err != nil {
		return nil, fmt.Errorf("lookup user teams: %w", err)
	}

	var ids []uuid.UUID
	for {
		resp, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return ids, nil
		}
		if err != nil {
			return nil, fmt.Errorf("lookup user teams: %w", err)
		}
		id, err := uuid.Parse(resp.GetResourceObjectId())
		if err != nil {
			return nil, fmt.Errorf("team id %q: %w", resp.GetResourceObjectId(), err)
		}
		ids = append(ids, id)
	}
}
