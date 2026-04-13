package model

import (
	"time"

	"github.com/google/uuid"
)

type CreditHistorySnapshot struct {
	ID            uuid.UUID
	ApplicationID uuid.UUID

	BureauLoansCount     float64
	BureauActiveLoans    float64
	BureauTotalCreditSum float64
	BureauTotalDebt      float64
	BureauTotalOverdue   float64

	CreatedAt time.Time
}
