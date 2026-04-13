package repository

import (
	"context"
	"fmt"

	"ScoringApp/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ScoringRepository struct {
	db *pgxpool.Pool
}

func NewScoringRepository(db *pgxpool.Pool) *ScoringRepository {
	return &ScoringRepository{db: db}
}

func (r *ScoringRepository) Create(ctx context.Context, result *model.ScoringResult) error {
	query := `
		INSERT INTO scoring_results (
			id,
			application_id,
			default_probability,
			score,
			risk_category,
			preliminary_decision,
			created_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		result.ID,
		result.ApplicationID,
		result.DefaultProbability,
		result.Score,
		result.RiskCategory,
		result.PreliminaryDecision,
		result.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert scoring result: %w", err)
	}

	return nil
}

func (r *ScoringRepository) GetLatestByApplicationID(
	ctx context.Context,
	applicationID uuid.UUID,
) (*model.ScoringResult, error) {
	query := `
		SELECT
			id,
			application_id,
			default_probability,
			score,
			risk_category,
			preliminary_decision,
			created_at
		FROM scoring_results
		WHERE application_id = $1
		ORDER BY created_at DESC
		LIMIT 1
	`

	var result model.ScoringResult

	err := r.db.QueryRow(ctx, query, applicationID).Scan(
		&result.ID,
		&result.ApplicationID,
		&result.DefaultProbability,
		&result.Score,
		&result.RiskCategory,
		&result.PreliminaryDecision,
		&result.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get latest scoring result by application id: %w", err)
	}

	return &result, nil
}
