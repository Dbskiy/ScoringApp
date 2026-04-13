package repository

import (
	"context"
	"fmt"

	"ScoringApp/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ApplicationDecisionRepository struct {
	db *pgxpool.Pool
}

func NewApplicationDecisionRepository(db *pgxpool.Pool) *ApplicationDecisionRepository {
	return &ApplicationDecisionRepository{db: db}
}

func (r *ApplicationDecisionRepository) Create(ctx context.Context, decision *model.ApplicationDecision) error {
	query := `
		INSERT INTO application_decisions (
			id,
			application_id,
			operator_id,
			decision,
			comment,
			created_at
		)
		VALUES ($1,$2,$3,$4,$5,$6)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		decision.ID,
		decision.ApplicationID,
		decision.OperatorID,
		decision.Decision,
		decision.Comment,
		decision.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert application decision: %w", err)
	}

	return nil
}

func (r *ApplicationDecisionRepository) GetLatestByApplicationID(
	ctx context.Context,
	applicationID uuid.UUID,
) (*model.ApplicationDecision, error) {
	query := `
		SELECT
			id,
			application_id,
			operator_id,
			decision,
			comment,
			created_at
		FROM application_decisions
		WHERE application_id = $1
		ORDER BY created_at DESC
		LIMIT 1
	`

	var decision model.ApplicationDecision

	err := r.db.QueryRow(ctx, query, applicationID).Scan(
		&decision.ID,
		&decision.ApplicationID,
		&decision.OperatorID,
		&decision.Decision,
		&decision.Comment,
		&decision.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get latest application decision: %w", err)
	}

	return &decision, nil
}
