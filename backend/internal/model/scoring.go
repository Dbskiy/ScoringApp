package model

import (
	"time"

	"ScoringApp/internal/types"

	"github.com/google/uuid"
)

type ScoringResult struct {
	ID                  uuid.UUID                 `db:"id"`
	ApplicationID       uuid.UUID                 `db:"application_id"`
	DefaultProbability  float64                   `db:"default_probability"`
	Score               int                       `db:"score"`
	RiskCategory        types.RiskCategory        `db:"risk_category"`
	PreliminaryDecision types.PreliminaryDecision `db:"preliminary_decision"`
	CreatedAt           time.Time                 `db:"created_at"`
}
