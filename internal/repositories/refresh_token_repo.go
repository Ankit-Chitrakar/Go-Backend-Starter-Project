package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/Ankit-Chitrakar/todo-app/internal/core/domain"
	"github.com/Ankit-Chitrakar/todo-app/internal/core/ports"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type refreshTokenRepository struct {
	db *pgxpool.Pool
}

func NewRefreshTokenRepository(db *pgxpool.Pool) ports.RefreshTokenRepository {
	return &refreshTokenRepository{
		db: db,
	}
}

// Create stores the TOKEN HASH (not the raw token) in the database
func (r *refreshTokenRepository) Create(ctx context.Context, userID int, tokenHash string, expiresAt time.Time) (*domain.RefreshToken, error) {
	query := `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, token_hash, expires_at, created_at, revoked_at
	`

	var rt domain.RefreshToken

	r.db.QueryRow(ctx, query, userID, tokenHash, expiresAt).Scan(
		&rt.ID,
        &rt.UserID,
        &rt.TokenHash,
        &rt.ExpiresAt,
        &rt.CreatedAt,
        &rt.RevokedAt,
	)

	return &rt, nil
}

// GetByTokenHash retrieves a token record by its hash
// The caller must hash the token before calling this method
func (r *refreshTokenRepository) GetByTokenHash(ctx context.Context, tokenHash string) (*domain.RefreshToken, error) {
	query := `
		SELECT id, user_id, token_hash, expires_at, created_at, revoked_at
		FROM refresh_tokens
		WHERE token_hash = $1
	`

	var rt domain.RefreshToken
	err := r.db.QueryRow(ctx, query, tokenHash).Scan(
		&rt.ID,
		&rt.UserID,
		&rt.TokenHash,
		&rt.ExpiresAt,
		&rt.CreatedAt,
		&rt.RevokedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("refresh token not found")
	}

	return &rt, err

}

// RevokeByTokenHash revokes a token by its hash
// The caller must hash the token before calling this method
func (r *refreshTokenRepository) RevokeByTokenHash(ctx context.Context, tokenHash string) error {
	query := `
		UPDATE refresh_tokens
		SET revoked_at = $1
		WHERE token_hash = $2 AND revoked_at is NULL
	`

	tag, err := r.db.Exec(ctx, query, time.Now(), tokenHash)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return errors.New("refresh token not found or already revoked")
	}

	return nil
}

// RevokeAllByUserID revokes all active tokens for a user
// Useful for "logout from all devices" functionality
func (r *refreshTokenRepository) RevokeAllByUserID(ctx context.Context, userID int) error {
	query := `
		UPDATE refresh_tokens 
		SET revoked_at = $1
		WHERE user_id = $2 AND revoked_at IS NULL
	`

	_, err := r.db.Exec(ctx, query, time.Now(), userID)
	return err
}

// DeleteExpired removes expired tokens from database
func (r *refreshTokenRepository) DeleteExpired(ctx context.Context) error {
	query := `
		DELETE FROM refresh_tokens
		WHERE expires_at < $1
	`

	_, err := r.db.Exec(ctx, query, time.Now())
	return err
}