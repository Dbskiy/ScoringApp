package repository

import (
	"context"
	"fmt"

	"ScoringApp/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type CreditHistorySnapshotRepository struct {
	db *pgxpool.Pool
}

func NewCreditHistorySnapshotRepository(db *pgxpool.Pool) *CreditHistorySnapshotRepository {
	return &CreditHistorySnapshotRepository{db: db}
}

func (r *CreditHistorySnapshotRepository) Create(ctx context.Context, item *model.CreditHistorySnapshot) error {
	query := `
		INSERT INTO credit_history_snapshots (
			id,
			application_id,
			bureau_loans_count,
			bureau_active_loans,
			bureau_total_credit_sum,
			bureau_total_debt,
			bureau_total_overdue,
			created_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		item.ID,
		item.ApplicationID,
		item.BureauLoansCount,
		item.BureauActiveLoans,
		item.BureauTotalCreditSum,
		item.BureauTotalDebt,
		item.BureauTotalOverdue,
		item.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert credit history snapshot: %w", err)
	}

	return nil
}

func (r *CreditHistorySnapshotRepository) GetLatestByApplicationID(
	ctx context.Context,
	applicationID string,
) (*model.CreditHistorySnapshot, error) {
	query := `
		SELECT
			id,
			application_id,
			bureau_loans_count,
			bureau_active_loans,
			bureau_total_credit_sum,
			bureau_total_debt,
			bureau_total_overdue,
			created_at
		FROM credit_history_snapshots
		WHERE application_id = $1
		ORDER BY created_at DESC
		LIMIT 1
	`

	var item model.CreditHistorySnapshot

	err := r.db.QueryRow(ctx, query, applicationID).Scan(
		&item.ID,
		&item.ApplicationID,
		&item.BureauLoansCount,
		&item.BureauActiveLoans,
		&item.BureauTotalCreditSum,
		&item.BureauTotalDebt,
		&item.BureauTotalOverdue,
		&item.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get latest credit history snapshot: %w", err)
	}

	return &item, nil
}
