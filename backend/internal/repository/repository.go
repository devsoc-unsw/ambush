// Package repository holds the models and errors returned by the postgres and
// spicedb repositories, so the service doesn't depend on either one directly.
package repository

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrOrgNotFound   = errors.New("org not found")
	ErrTeamNotFound  = errors.New("team not found")
	ErrRoleNotFound  = errors.New("role not found")
	ErrAlreadyMember = errors.New("user already holds this role")
)

type Org struct {
	ID         uuid.UUID
	Name       string
	Slug       string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	ArchivedAt *time.Time // display only: SpiceDB decides archive state (service.Archives)
}

type Team struct {
	ID         uuid.UUID
	Name       string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	ArchivedAt *time.Time // display only: SpiceDB decides archive state (service.Archives)
}

type Role struct {
	ID         uuid.UUID
	Name       string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	ArchivedAt *time.Time // display only: SpiceDB decides archive state (service.Archives)
}
