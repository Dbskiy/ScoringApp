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

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user *model.User) error {
	query := `
		INSERT INTO users (
			id,
			last_name,
			first_name,
			middle_name,
			phone,
			password_hash,
			role,
			is_deleted,
			deleted_at,
			created_at,
			updated_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		user.ID,
		user.LastName,
		user.FirstName,
		user.MiddleName,
		user.Phone,
		user.PasswordHash,
		user.Role,
		user.IsDeleted,
		user.DeletedAt,
		user.CreatedAt,
		user.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert user: %w", err)
	}

	return nil
}

func (r *UserRepository) GetByPhone(ctx context.Context, phone string) (*model.User, error) {
	query := `
		SELECT
			id,
			last_name,
			first_name,
			middle_name,
			phone,
			password_hash,
			role,
			is_deleted,
			deleted_at,
			created_at,
			updated_at
		FROM users
		WHERE phone = $1
		LIMIT 1
	`

	var user model.User

	err := r.db.QueryRow(ctx, query, phone).Scan(
		&user.ID,
		&user.LastName,
		&user.FirstName,
		&user.MiddleName,
		&user.Phone,
		&user.PasswordHash,
		&user.Role,
		&user.IsDeleted,
		&user.DeletedAt,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get user by phone: %w", err)
	}

	return &user, nil
}

func (r *UserRepository) ExistsByPhone(ctx context.Context, phone string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE phone = $1)`

	var exists bool
	if err := r.db.QueryRow(ctx, query, phone).Scan(&exists); err != nil {
		return false, fmt.Errorf("check user exists by phone: %w", err)
	}

	return exists, nil
}

func (r *UserRepository) SoftDelete(ctx context.Context, userID uuid.UUID) error {
	query := `
		UPDATE users
		SET is_deleted = TRUE,
			deleted_at = $2,
			updated_at = $2
		WHERE id = $1
	`

	now := time.Now()

	_, err := r.db.Exec(ctx, query, userID, now)
	if err != nil {
		return fmt.Errorf("soft delete user: %w", err)
	}

	return nil
}

func (r *UserRepository) Restore(ctx context.Context, userID uuid.UUID) error {
	query := `
		UPDATE users
		SET is_deleted = FALSE,
			deleted_at = NULL,
			updated_at = $2
		WHERE id = $1
	`

	now := time.Now()

	_, err := r.db.Exec(ctx, query, userID, now)
	if err != nil {
		return fmt.Errorf("restore user: %w", err)
	}

	return nil
}

func (r *UserRepository) UpdateRole(ctx context.Context, userID uuid.UUID, role types.UserRole) error {
	query := `
		UPDATE users
		SET role = $2,
			updated_at = $3
		WHERE id = $1
	`

	now := time.Now()

	_, err := r.db.Exec(ctx, query, userID, role, now)
	if err != nil {
		return fmt.Errorf("update user role: %w", err)
	}

	return nil
}

func (r *UserRepository) UpdatePassword(ctx context.Context, userID uuid.UUID, passwordHash string) error {
	query := `
		UPDATE users
		SET password_hash = $2,
			updated_at = $3
		WHERE id = $1
	`

	now := time.Now()

	_, err := r.db.Exec(ctx, query, userID, passwordHash, now)
	if err != nil {
		return fmt.Errorf("update user password: %w", err)
	}

	return nil
}
