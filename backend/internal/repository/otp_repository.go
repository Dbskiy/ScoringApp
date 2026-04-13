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

type OTPRepository struct {
	db *pgxpool.Pool
}

func NewOTPRepository(db *pgxpool.Pool) *OTPRepository {
	return &OTPRepository{db: db}
}

func (r *OTPRepository) Create(ctx context.Context, otp *model.OTPCode) error {
	query := `
		INSERT INTO otp_codes (
			id,
			phone,
			code_hash,
			purpose,
			expires_at,
			attempts,
			blocked_until,
			is_used,
			created_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		otp.ID,
		otp.Phone,
		otp.CodeHash,
		otp.Purpose,
		otp.ExpiresAt,
		otp.Attempts,
		otp.BlockedUntil,
		otp.IsUsed,
		otp.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert otp code: %w", err)
	}

	return nil
}

func (r *OTPRepository) GetLatestByPhoneAndPurpose(
	ctx context.Context,
	phone string,
	purpose types.OTPPurpose,
) (*model.OTPCode, error) {
	query := `
		SELECT
			id,
			phone,
			code_hash,
			purpose,
			expires_at,
			attempts,
			blocked_until,
			is_used,
			created_at
		FROM otp_codes
		WHERE phone = $1
		  AND purpose = $2
		ORDER BY created_at DESC
		LIMIT 1
	`

	var otp model.OTPCode

	err := r.db.QueryRow(ctx, query, phone, purpose).Scan(
		&otp.ID,
		&otp.Phone,
		&otp.CodeHash,
		&otp.Purpose,
		&otp.ExpiresAt,
		&otp.Attempts,
		&otp.BlockedUntil,
		&otp.IsUsed,
		&otp.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get latest otp by phone and purpose: %w", err)
	}

	return &otp, nil
}

func (r *OTPRepository) IncrementAttempts(ctx context.Context, otpID uuid.UUID) error {
	query := `
		UPDATE otp_codes
		SET attempts = attempts + 1
		WHERE id = $1
	`

	_, err := r.db.Exec(ctx, query, otpID)
	if err != nil {
		return fmt.Errorf("increment otp attempts: %w", err)
	}

	return nil
}

func (r *OTPRepository) MarkUsed(ctx context.Context, otpID uuid.UUID) error {
	query := `
		UPDATE otp_codes
		SET is_used = TRUE
		WHERE id = $1
	`

	_, err := r.db.Exec(ctx, query, otpID)
	if err != nil {
		return fmt.Errorf("mark otp as used: %w", err)
	}

	return nil
}

func (r *OTPRepository) SetBlockedUntil(ctx context.Context, otpID uuid.UUID, blockedUntil time.Time) error {
	query := `
		UPDATE otp_codes
		SET blocked_until = $2
		WHERE id = $1
	`

	_, err := r.db.Exec(ctx, query, otpID, blockedUntil)
	if err != nil {
		return fmt.Errorf("set otp blocked_until: %w", err)
	}

	return nil
}
