package refreshtoken

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// RefreshToken represents a stored refresh token.
type RefreshToken struct {
	ID        uint64
	UserID    uint64
	Token     string
	ExpiresAt time.Time
	CreatedAt time.Time
}

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

// Create stores a new refresh token in the database.
func (s *Service) Create(ctx context.Context, userID uint64, token string, expiresAt time.Time) error {
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO refresh_tokens (user_id, token, expires_at) VALUES (?, ?, ?)",
		userID, token, expiresAt,
	)
	if err != nil {
		return fmt.Errorf("inserting refresh token: %w", err)
	}
	return nil
}

// Validate finds a refresh token, checks it hasn't expired, and returns the user ID.
func (s *Service) Validate(ctx context.Context, token string) (uint64, error) {
	var rt RefreshToken
	err := s.db.QueryRowContext(ctx,
		"SELECT id, user_id, token, expires_at FROM refresh_tokens WHERE token = ?",
		token,
	).Scan(&rt.ID, &rt.UserID, &rt.Token, &rt.ExpiresAt)
	if err != nil {
		return 0, fmt.Errorf("refresh token not found")
	}

	if time.Now().After(rt.ExpiresAt) {
		// Clean up expired token.
		s.db.ExecContext(ctx, "DELETE FROM refresh_tokens WHERE id = ?", rt.ID)
		return 0, fmt.Errorf("refresh token expired")
	}

	return rt.UserID, nil
}

// Revoke deletes a specific refresh token (used for logout).
func (s *Service) Revoke(ctx context.Context, token string) error {
	_, err := s.db.ExecContext(ctx,
		"DELETE FROM refresh_tokens WHERE token = ?",
		token,
	)
	if err != nil {
		return fmt.Errorf("revoking refresh token: %w", err)
	}
	return nil
}

// RevokeAllForUser deletes all refresh tokens for a user (used for "logout everywhere").
func (s *Service) RevokeAllForUser(ctx context.Context, userID uint64) error {
	_, err := s.db.ExecContext(ctx,
		"DELETE FROM refresh_tokens WHERE user_id = ?",
		userID,
	)
	if err != nil {
		return fmt.Errorf("revoking all refresh tokens: %w", err)
	}
	return nil
}
