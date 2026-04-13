package repository

import (
	"ScoringApp/internal/types"
	"context"
	"fmt"
	"time"

	"ScoringApp/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ApplicationRepository struct {
	db *pgxpool.Pool
}

func NewApplicationRepository(db *pgxpool.Pool) *ApplicationRepository {
	return &ApplicationRepository{db: db}
}

func (r *ApplicationRepository) Create(ctx context.Context, app *model.CreditApplication) error {
	query := `
		INSERT INTO credit_applications (
			id,
			client_id,
			application_number,
			status,
			credit_amount,
			credit_term_years,
			purpose,
			full_name,
			phone,
			consent,
			passport,
			birth_date,
			birth_place,
			department_code,
			issue_date,
			issued_by,
			postal_code,
			region,
			street,
			house,
			building,
			apartment,
			employment_type,
			organization,
			position,
			experience_years,
			experience_months,
			experience_days,
			work_address,
			monthly_income,
			family_status,
			snils,
			education,
			created_at,
			updated_at
		)
		VALUES (
			$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,
			$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,
			$21,$22,$23,$24,$25,$26,$27,$28,$29,$30,
			$31,$32,$33,$34,$35
		)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		app.ID,
		app.ClientID,
		app.ApplicationNumber,
		app.Status,
		app.CreditAmount,
		app.CreditTermYears,
		app.Purpose,
		app.FullName,
		app.Phone,
		app.Consent,
		app.Passport,
		app.BirthDate,
		app.BirthPlace,
		app.DepartmentCode,
		app.IssueDate,
		app.IssuedBy,
		app.PostalCode,
		app.Region,
		app.Street,
		app.House,
		app.Building,
		app.Apartment,
		app.EmploymentType,
		app.Organization,
		app.Position,
		app.ExperienceYears,
		app.ExperienceMonths,
		app.ExperienceDays,
		app.WorkAddress,
		app.MonthlyIncome,
		app.FamilyStatus,
		app.SNILS,
		app.Education,
		app.CreatedAt,
		app.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert credit application: %w", err)
	}

	return nil
}

func (r *ApplicationRepository) GetByIDAndClientID(
	ctx context.Context,
	applicationID uuid.UUID,
	clientID uuid.UUID,
) (*model.CreditApplication, error) {
	query := `
		SELECT
			id,
			client_id,
			application_number,
			status,
			credit_amount,
			credit_term_years,
			purpose,
			full_name,
			phone,
			consent,
			passport,
			birth_date,
			birth_place,
			department_code,
			issue_date,
			issued_by,
			postal_code,
			region,
			street,
			house,
			building,
			apartment,
			employment_type,
			organization,
			position,
			experience_years,
			experience_months,
			experience_days,
			work_address,
			monthly_income,
			family_status,
			snils,
			education,
			created_at,
			updated_at
		FROM credit_applications
		WHERE id = $1 AND client_id = $2
		LIMIT 1
	`

	var app model.CreditApplication

	err := r.db.QueryRow(ctx, query, applicationID, clientID).Scan(
		&app.ID,
		&app.ClientID,
		&app.ApplicationNumber,
		&app.Status,
		&app.CreditAmount,
		&app.CreditTermYears,
		&app.Purpose,
		&app.FullName,
		&app.Phone,
		&app.Consent,
		&app.Passport,
		&app.BirthDate,
		&app.BirthPlace,
		&app.DepartmentCode,
		&app.IssueDate,
		&app.IssuedBy,
		&app.PostalCode,
		&app.Region,
		&app.Street,
		&app.House,
		&app.Building,
		&app.Apartment,
		&app.EmploymentType,
		&app.Organization,
		&app.Position,
		&app.ExperienceYears,
		&app.ExperienceMonths,
		&app.ExperienceDays,
		&app.WorkAddress,
		&app.MonthlyIncome,
		&app.FamilyStatus,
		&app.SNILS,
		&app.Education,
		&app.CreatedAt,
		&app.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get application by id and client id: %w", err)
	}

	return &app, nil
}

func (r *ApplicationRepository) ListByClientID(
	ctx context.Context,
	clientID uuid.UUID,
) ([]*model.CreditApplication, error) {
	query := `
		SELECT
			id,
			client_id,
			application_number,
			status,
			credit_amount,
			credit_term_years,
			purpose,
			full_name,
			phone,
			consent,
			passport,
			birth_date,
			birth_place,
			department_code,
			issue_date,
			issued_by,
			postal_code,
			region,
			street,
			house,
			building,
			apartment,
			employment_type,
			organization,
			position,
			experience_years,
			experience_months,
			experience_days,
			work_address,
			monthly_income,
			family_status,
			snils,
			education,
			created_at,
			updated_at
		FROM credit_applications
		WHERE client_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, clientID)
	if err != nil {
		return nil, fmt.Errorf("list applications by client id: %w", err)
	}
	defer rows.Close()

	var applications []*model.CreditApplication

	for rows.Next() {
		var app model.CreditApplication

		if err := rows.Scan(
			&app.ID,
			&app.ClientID,
			&app.ApplicationNumber,
			&app.Status,
			&app.CreditAmount,
			&app.CreditTermYears,
			&app.Purpose,
			&app.FullName,
			&app.Phone,
			&app.Consent,
			&app.Passport,
			&app.BirthDate,
			&app.BirthPlace,
			&app.DepartmentCode,
			&app.IssueDate,
			&app.IssuedBy,
			&app.PostalCode,
			&app.Region,
			&app.Street,
			&app.House,
			&app.Building,
			&app.Apartment,
			&app.EmploymentType,
			&app.Organization,
			&app.Position,
			&app.ExperienceYears,
			&app.ExperienceMonths,
			&app.ExperienceDays,
			&app.WorkAddress,
			&app.MonthlyIncome,
			&app.FamilyStatus,
			&app.SNILS,
			&app.Education,
			&app.CreatedAt,
			&app.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan application row: %w", err)
		}

		applications = append(applications, &app)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate applications rows: %w", err)
	}

	return applications, nil
}

func (r *ApplicationRepository) UpdateStatus(
	ctx context.Context,
	applicationID uuid.UUID,
	status types.ApplicationStatus,
) error {
	query := `
		UPDATE credit_applications
		SET status = $2,
			updated_at = NOW()
		WHERE id = $1
	`

	_, err := r.db.Exec(ctx, query, applicationID, status)
	if err != nil {
		return fmt.Errorf("update application status: %w", err)
	}

	return nil
}

func GenerateApplicationNumber(now time.Time) string {
	return fmt.Sprintf("APP-%s-%s", now.Format("20060102150405"), uuid.NewString()[:8])
}
