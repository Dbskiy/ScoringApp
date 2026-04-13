package repository

import (
	"context"
	"fmt"

	"ScoringApp/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ExternalVerificationRepository struct {
	db *pgxpool.Pool
}

func NewExternalVerificationRepository(db *pgxpool.Pool) *ExternalVerificationRepository {
	return &ExternalVerificationRepository{db: db}
}

func (r *ExternalVerificationRepository) Create(ctx context.Context, item *model.ExternalVerificationResult) error {
	query := `
		INSERT INTO external_verification_results (
			id,
			application_id,
			passport_valid,
			passport_status_code,
			passport_status_text,
			employer_verified,
			employer_active,
			employer_status_text,
			fssp_debt_found,
			fssp_debt_count,
			fssp_total_debt,
			bankruptcy_found,
			bankruptcy_status,
			bankruptcy_case_number,
			bankruptcy_active,
			created_at
		)
		VALUES (
			$1,$2,$3,$4,$5,
			$6,$7,$8,
			$9,$10,$11,
			$12,$13,$14,$15,
			$16
		)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		item.ID,
		item.ApplicationID,
		item.PassportValid,
		item.PassportStatusCode,
		item.PassportStatusText,
		item.EmployerVerified,
		item.EmployerActive,
		item.EmployerStatusText,
		item.FSSPDebtFound,
		item.FSSPDebtCount,
		item.FSSPTotalDebt,
		item.BankruptcyFound,
		item.BankruptcyStatus,
		item.BankruptcyCaseNumber,
		item.BankruptcyActive,
		item.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert external verification result: %w", err)
	}

	return nil
}
