package model

import (
	"time"

	"ScoringApp/internal/types"

	"github.com/google/uuid"
)

type CreditApplication struct {
	ID                uuid.UUID               `db:"id"`
	ClientID          uuid.UUID               `db:"client_id"`
	ApplicationNumber string                  `db:"application_number"`
	Status            types.ApplicationStatus `db:"status"`

	// Step 1
	CreditAmount    float64 `db:"credit_amount"`
	CreditTermYears int     `db:"credit_term_years"`
	Purpose         string  `db:"purpose"`
	FullName        string  `db:"full_name"`
	Phone           string  `db:"phone"`
	Consent         bool    `db:"consent"`

	// Step 2
	Passport       string `db:"passport"`
	BirthDate      string `db:"birth_date"`
	BirthPlace     string `db:"birth_place"`
	DepartmentCode string `db:"department_code"`
	IssueDate      string `db:"issue_date"`
	IssuedBy       string `db:"issued_by"`
	PostalCode     string `db:"postal_code"`
	Region         string `db:"region"`
	Street         string `db:"street"`
	House          string `db:"house"`
	Building       string `db:"building"`
	Apartment      string `db:"apartment"`

	// Step 3
	EmploymentType   types.EmploymentType `db:"employment_type"`
	Organization     string               `db:"organization"`
	Position         string               `db:"position"`
	ExperienceYears  int                  `db:"experience_years"`
	ExperienceMonths int                  `db:"experience_months"`
	ExperienceDays   int                  `db:"experience_days"`
	WorkAddress      string               `db:"work_address"`

	// Step 4
	MonthlyIncome float64              `db:"monthly_income"`
	FamilyStatus  types.FamilyStatus   `db:"family_status"`
	SNILS         string               `db:"snils"`
	Education     types.EducationLevel `db:"education"`

	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}
