package repository

import (
	"context"
	"fmt"

	"ScoringApp/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ManualVerificationRepository struct {
	db *pgxpool.Pool
}

func NewManualVerificationRepository(db *pgxpool.Pool) *ManualVerificationRepository {
	return &ManualVerificationRepository{db: db}
}

func (r *ManualVerificationRepository) Create(ctx context.Context, verification *model.ManualVerification) error {
	query := `
		INSERT INTO manual_verifications (
			id,
			application_id,
			operator_id,
			result,
			comment,
			created_at
		)
		VALUES ($1,$2,$3,$4,$5,$6)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		verification.ID,
		verification.ApplicationID,
		verification.OperatorID,
		verification.Result,
		verification.Comment,
		verification.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert manual verification: %w", err)
	}

	return nil
}

func (r *ManualVerificationRepository) GetLatestByApplicationID(
	ctx context.Context,
	applicationID uuid.UUID,
) (*model.ManualVerification, error) {
	query := `
		SELECT
			id,
			application_id,
			operator_id,
			result,
			comment,
			created_at
		FROM manual_verifications
		WHERE application_id = $1
		ORDER BY created_at DESC
		LIMIT 1
	`

	var verification model.ManualVerification

	err := r.db.QueryRow(ctx, query, applicationID).Scan(
		&verification.ID,
		&verification.ApplicationID,
		&verification.OperatorID,
		&verification.Result,
		&verification.Comment,
		&verification.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get latest manual verification: %w", err)
	}

	return &verification, nil
}
