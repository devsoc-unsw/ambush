package spicedb

import (
	"context"
	"fmt"

	v1 "github.com/authzed/authzed-go/proto/authzed/api/v1"
	"github.com/authzed/authzed-go/v1"
	"github.com/google/uuid"
)

// ArchiveRepo answers "is this archived?" from SpiceDB, which owns archive
// state. Archiving cascades in the schema: an archived org archives its teams,
// an archived team archives its subteams, and both archive their roles.
type ArchiveRepo struct {
	c *authzed.Client
}

func NewArchiveRepo(c *authzed.Client) *ArchiveRepo {
	return &ArchiveRepo{c: c}
}

func (r *ArchiveRepo) OrgArchived(ctx context.Context, id uuid.UUID) (bool, error) {
	return r.isArchived(ctx, object(typeOrg, id))
}

func (r *ArchiveRepo) TeamArchived(ctx context.Context, id uuid.UUID) (bool, error) {
	return r.isArchived(ctx, object(typeTeam, id))
}

func (r *ArchiveRepo) RoleArchived(ctx context.Context, id uuid.UUID) (bool, error) {
	return r.isArchived(ctx, object(typeRole, id))
}

// archiveProbe is the subject for is_archived checks. archived is written as
// archived@user:*, which matches every user, so any user id works here.
var archiveProbe = &v1.SubjectReference{Object: object(typeUser, uuid.Nil)}

// isArchived checks resource#is_archived. It reads fully consistent, so an
// archive written moments ago is never missed before a write that depends on it.
func (r *ArchiveRepo) isArchived(
	ctx context.Context, resource *v1.ObjectReference,
) (bool, error) {
	resp, err := r.c.CheckPermission(ctx, &v1.CheckPermissionRequest{
		Consistency: &v1.Consistency{
			Requirement: &v1.Consistency_FullyConsistent{FullyConsistent: true},
		},
		Resource:   resource,
		Permission: permIsArchived,
		Subject:    archiveProbe,
	})
	if err != nil {
		return false, fmt.Errorf(
			"check %s:%s archived: %w",
			resource.GetObjectType(), resource.GetObjectId(), err,
		)
	}
	return resp.GetPermissionship() ==
		v1.CheckPermissionResponse_PERMISSIONSHIP_HAS_PERMISSION, nil
}
