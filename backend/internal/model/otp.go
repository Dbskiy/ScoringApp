package model

import (
	"time"

	"ScoringApp/internal/types"

	"github.com/google/uuid"
)

type OTPCode struct {
	ID           uuid.UUID        `db:"id"`
	Phone        string           `db:"phone"`
	CodeHash     string           `db:"code_hash"`
	Purpose      types.OTPPurpose `db:"purpose"`
	ExpiresAt    time.Time        `db:"expires_at"`
	Attempts     int              `db:"attempts"`
	BlockedUntil *time.Time       `db:"blocked_until"`
	IsUsed       bool             `db:"is_used"`
	CreatedAt    time.Time        `db:"created_at"`
}
