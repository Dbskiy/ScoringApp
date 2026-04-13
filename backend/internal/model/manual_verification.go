package model

import (
	"time"

	"ScoringApp/internal/types"

	"github.com/google/uuid"
)

type ManualVerification struct {
	ID            uuid.UUID
	ApplicationID uuid.UUID
	OperatorID    uuid.UUID
	Result        types.ManualVerificationResult
	Comment       string
	CreatedAt     time.Time
}
