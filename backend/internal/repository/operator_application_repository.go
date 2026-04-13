package repository

import (
	"context"
	"fmt"
	"time"

	"ScoringApp/internal/model"
	"ScoringApp/internal/types"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OperatorApplicationRepository struct {
	db *pgxpool.Pool
}

func NewOperatorApplicationRepository(db *pgxpool.Pool) *OperatorApplicationRepository {
	return &OperatorApplicationRepository{db: db}
}

func (r *OperatorApplicationRepository) ListPending(ctx context.Context) ([]*model.CreditApplication, error) {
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
		WHERE status = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(
		ctx,
		query,
		types.ApplicationStatusManualReview,
	)

	if err != nil {
		return nil, fmt.Errorf("list pending applications: %w", err)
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
			return nil, fmt.Errorf("scan pending application row: %w", err)
		}

		applications = append(applications, &app)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate pending application rows: %w", err)
	}

	return applications, nil
}

func (r *OperatorApplicationRepository) GetByID(
	ctx context.Context,
	applicationID uuid.UUID,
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
		WHERE id = $1
		LIMIT 1
	`

	var app model.CreditApplication

	err := r.db.QueryRow(ctx, query, applicationID).Scan(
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
		return nil, fmt.Errorf("get application by id for operator: %w", err)
	}

	return &app, nil
}

func (r *OperatorApplicationRepository) UpdateStatus(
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

func (r *OperatorApplicationRepository) ListReports(ctx context.Context) ([]*model.ReportListItem, error) {
	query := `
		SELECT
			a.id::text,
			a.application_number,
			a.full_name,
			a.status::text,
			COALESCE(s.score, 0),
			COALESCE(s.risk_category::text, ''),
			COALESCE(d.decision::text, ''),
			a.created_at
		FROM credit_applications a
		LEFT JOIN LATERAL (
			SELECT
				score,
				risk_category,
				created_at
			FROM scoring_results
			WHERE application_id = a.id
			ORDER BY created_at DESC
			LIMIT 1
		) s ON TRUE
		LEFT JOIN LATERAL (
			SELECT
				decision,
				comment,
				created_at
			FROM application_decisions
			WHERE application_id = a.id
			ORDER BY created_at DESC
			LIMIT 1
		) d ON TRUE
		ORDER BY a.created_at DESC
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list reports: %w", err)
	}
	defer rows.Close()

	var items []*model.ReportListItem

	for rows.Next() {
		var item model.ReportListItem

		if err := rows.Scan(
			&item.ApplicationID,
			&item.ApplicationNumber,
			&item.ClientFullName,
			&item.Status,
			&item.Score,
			&item.RiskCategory,
			&item.Decision,
			&item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan report list item: %w", err)
		}

		items = append(items, &item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate report list rows: %w", err)
	}

	return items, nil
}

func (r *OperatorApplicationRepository) GetReportByApplicationID(
	ctx context.Context,
	applicationID uuid.UUID,
) (*model.ReportDetails, error) {
	query := `
		SELECT
			a.id::text,
			a.application_number,
			a.full_name,
			a.status::text,
			COALESCE(s.score, 0),
			COALESCE(s.risk_category::text, ''),
			COALESCE(d.decision::text, ''),
			COALESCE(d.comment, ''),
			d.created_at
		FROM credit_applications a
		LEFT JOIN LATERAL (
			SELECT
				score,
				risk_category,
				created_at
			FROM scoring_results
			WHERE application_id = a.id
			ORDER BY created_at DESC
			LIMIT 1
		) s ON TRUE
		LEFT JOIN LATERAL (
			SELECT
				decision,
				comment,
				created_at
			FROM application_decisions
			WHERE application_id = a.id
			ORDER BY created_at DESC
			LIMIT 1
		) d ON TRUE
		WHERE a.id = $1
		LIMIT 1
	`

	var item model.ReportDetails
	var decisionTime *time.Time

	err := r.db.QueryRow(ctx, query, applicationID).Scan(
		&item.ApplicationID,
		&item.ApplicationNumber,
		&item.ClientFullName,
		&item.Status,
		&item.Score,
		&item.RiskCategory,
		&item.Decision,
		&item.OperatorComment,
		&decisionTime,
	)
	if err != nil {
		return nil, fmt.Errorf("get report by application id: %w", err)
	}

	item.DecisionTime = decisionTime
	item.GeneratedAt = time.Now()

	return &item, nil
}
