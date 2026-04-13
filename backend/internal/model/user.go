package model

import (
	"time"

	"ScoringApp/internal/types"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID      `db:"id"`
	LastName     string         `db:"last_name"`
	FirstName    string         `db:"first_name"`
	MiddleName   string         `db:"middle_name"`
	Phone        string         `db:"phone"`
	PasswordHash string         `db:"password_hash"`
	Role         types.UserRole `db:"role"`
	IsDeleted    bool           `db:"is_deleted"`
	DeletedAt    *time.Time     `db:"deleted_at"`
	CreatedAt    time.Time      `db:"created_at"`
	UpdatedAt    time.Time      `db:"updated_at"`
}
