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

type AdminUserRepository struct {
	db *pgxpool.Pool
}

func NewAdminUserRepository(db *pgxpool.Pool) *AdminUserRepository {
	return &AdminUserRepository{db: db}
}

func (r *AdminUserRepository) ListActive(ctx context.Context) ([]*model.User, error) {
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
		WHERE is_deleted = FALSE
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list active users: %w", err)
	}
	defer rows.Close()

	var users []*model.User

	for rows.Next() {
		var user model.User

		if err := rows.Scan(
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
		); err != nil {
			return nil, fmt.Errorf("scan active user row: %w", err)
		}

		users = append(users, &user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate active users rows: %w", err)
	}

	return users, nil
}

func (r *AdminUserRepository) ListDeleted(ctx context.Context) ([]*model.User, error) {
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
		WHERE is_deleted = TRUE
		ORDER BY deleted_at DESC NULLS LAST
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list deleted users: %w", err)
	}
	defer rows.Close()

	var users []*model.User

	for rows.Next() {
		var user model.User

		if err := rows.Scan(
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
		); err != nil {
			return nil, fmt.Errorf("scan deleted user row: %w", err)
		}

		users = append(users, &user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate deleted users rows: %w", err)
	}

	return users, nil
}

func (r *AdminUserRepository) GetByID(ctx context.Context, userID uuid.UUID) (*model.User, error) {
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
		WHERE id = $1
		LIMIT 1
	`

	var user model.User

	err := r.db.QueryRow(ctx, query, userID).Scan(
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
		return nil, fmt.Errorf("get user by id: %w", err)
	}

	return &user, nil
}

func (r *AdminUserRepository) Update(ctx context.Context, user *model.User) error {
	query := `
		UPDATE users
		SET last_name = $2,
			first_name = $3,
			middle_name = $4,
			phone = $5,
			role = $6,
			updated_at = $7
		WHERE id = $1
	`

	now := time.Now()

	tag, err := r.db.Exec(
		ctx,
		query,
		user.ID,
		user.LastName,
		user.FirstName,
		user.MiddleName,
		user.Phone,
		user.Role,
		now,
	)
	if err != nil {
		return fmt.Errorf("update user: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("user not found")
	}

	return nil
}

func (r *AdminUserRepository) SoftDelete(ctx context.Context, userID uuid.UUID) error {
	query := `
		UPDATE users
		SET is_deleted = TRUE,
			deleted_at = $2,
			updated_at = $2
		WHERE id = $1
		  AND is_deleted = FALSE
	`

	now := time.Now()

	tag, err := r.db.Exec(ctx, query, userID, now)
	if err != nil {
		return fmt.Errorf("soft delete user: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("user not found or already deleted")
	}

	return nil
}

func (r *AdminUserRepository) Restore(ctx context.Context, userID uuid.UUID) error {
	query := `
		UPDATE users
		SET is_deleted = FALSE,
			deleted_at = NULL,
			updated_at = $2
		WHERE id = $1
		  AND is_deleted = TRUE
	`

	now := time.Now()

	tag, err := r.db.Exec(ctx, query, userID, now)
	if err != nil {
		return fmt.Errorf("restore user: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("deleted user not found")
	}

	return nil
}

func (r *AdminUserRepository) DeletePermanently(ctx context.Context, userID uuid.UUID) error {
	query := `DELETE FROM users WHERE id = $1`

	tag, err := r.db.Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("delete user permanently: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("user not found")
	}

	return nil
}

func (r *AdminUserRepository) UpdateRole(ctx context.Context, userID uuid.UUID, role types.UserRole) error {
	query := `
		UPDATE users
		SET role = $2,
			updated_at = NOW()
		WHERE id = $1
	`

	_, err := r.db.Exec(ctx, query, userID, role)
	if err != nil {
		return fmt.Errorf("update user role: %w", err)
	}

	return nil
}
