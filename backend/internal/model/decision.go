package model

import (
	"time"

	"ScoringApp/internal/types"

	"github.com/google/uuid"
)

type ApplicationDecision struct {
	ID            uuid.UUID           `db:"id"`
	ApplicationID uuid.UUID           `db:"application_id"`
	OperatorID    *uuid.UUID          `db:"operator_id"`
	Decision      types.FinalDecision `db:"decision"`
	Comment       string              `db:"comment"`
	CreatedAt     time.Time           `db:"created_at"`
}
