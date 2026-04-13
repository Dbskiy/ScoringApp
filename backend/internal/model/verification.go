package model

import (
	"time"

	"github.com/google/uuid"
)

type ExternalVerificationResult struct {
	ID            uuid.UUID
	ApplicationID uuid.UUID

	PassportValid      bool
	PassportStatusCode int
	PassportStatusText string

	EmployerVerified   bool
	EmployerActive     bool
	EmployerStatusText string

	FSSPDebtFound bool
	FSSPDebtCount int
	FSSPTotalDebt float64

	BankruptcyFound      bool
	BankruptcyStatus     string
	BankruptcyCaseNumber string
	BankruptcyActive     bool

	CreatedAt time.Time
}
