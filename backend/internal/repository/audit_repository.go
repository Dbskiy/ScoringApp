package repository

import (
	"context"
	"fmt"

	"ScoringApp/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AuditRepository struct {
	db *pgxpool.Pool
}

func NewAuditRepository(db *pgxpool.Pool) *AuditRepository {
	return &AuditRepository{db: db}
}

func (r *AuditRepository) Create(ctx context.Context, logRecord *model.AuditLog) error {
	query := `
		INSERT INTO audit_logs (
			id,
			user_id,
			role,
			action,
			entity_type,
			entity_id,
			result,
			created_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		logRecord.ID,
		logRecord.UserID,
		logRecord.Role,
		logRecord.Action,
		logRecord.EntityType,
		logRecord.EntityID,
		logRecord.Result,
		logRecord.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert audit log: %w", err)
	}

	return nil
}

func (r *AuditRepository) List(ctx context.Context) ([]*model.AuditLog, error) {
	query := `
		SELECT
			id,
			user_id,
			role,
			action,
			entity_type,
			entity_id,
			result,
			created_at
		FROM audit_logs
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list audit logs: %w", err)
	}
	defer rows.Close()

	var logs []*model.AuditLog

	for rows.Next() {
		var logRecord model.AuditLog

		if err := rows.Scan(
			&logRecord.ID,
			&logRecord.UserID,
			&logRecord.Role,
			&logRecord.Action,
			&logRecord.EntityType,
			&logRecord.EntityID,
			&logRecord.Result,
			&logRecord.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan audit log row: %w", err)
		}

		logs = append(logs, &logRecord)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate audit log rows: %w", err)
	}

	return logs, nil
}
