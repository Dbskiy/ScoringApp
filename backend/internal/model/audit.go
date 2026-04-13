package model

import (
	"time"

	"ScoringApp/internal/types"

	"github.com/google/uuid"
)

type AuditLog struct {
	ID         uuid.UUID             `db:"id"`
	UserID     *uuid.UUID            `db:"user_id"`
	Role       *types.UserRole       `db:"role"`
	Action     types.AuditAction     `db:"action"`
	EntityType types.AuditEntityType `db:"entity_type"`
	EntityID   *uuid.UUID            `db:"entity_id"`
	Result     types.AuditResult     `db:"result"`
	CreatedAt  time.Time             `db:"created_at"`
}
