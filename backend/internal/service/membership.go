package service

import (
	"context"

	"github.com/google/uuid"
)

type MembershipService struct {
	roles       RoleRepository
	memberships MembershipRepository
	archives    Archives
}

func NewMembershipService(
	roles RoleRepository, memberships MembershipRepository, archives Archives,
) *MembershipService {
	return &MembershipService{
		roles: roles, memberships: memberships, archives: archives,
	}
}

func (s *MembershipService) AddMembership(
	ctx context.Context, userID, roleID uuid.UUID,
) error {
	if _, err := s.roles.Get(ctx, roleID); err != nil {
		return err
	}
	// Includes an archived team, parent team or org: the holder would be
	// hidden by role#current_holder, so refuse rather than silently no-op.
	archived, err := s.archives.RoleArchived(ctx, roleID)
	if err != nil {
		return err
	}
	if archived {
		return ErrRoleArchived
	}
	return s.memberships.AddHolder(ctx, roleID, userID)
}
