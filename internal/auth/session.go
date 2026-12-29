package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNoSession = errors.New("no valid session")

type Sessions struct {
	pool *pgxpool.Pool
	TTL  time.Duration
}

func NewSessions(pool *pgxpool.Pool, ttl time.Duration) *Sessions {
	return &Sessions{pool: pool, TTL: ttl}
}

// Only the hash is stored, so a database leak does not expose live sessions.
func hashToken(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}

func (s *Sessions) Create(ctx context.Context, userID string) (string, error) {
	token := rand.Text()
	_, err := s.pool.Exec(ctx, "INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1,$2,$3)",
		hashToken(token), userID, time.Now().Add(s.TTL))
	return token, err
}

func (s *Sessions) UserID(ctx context.Context, token string) (string, error) {
	var id string
	err := s.pool.QueryRow(ctx, `SELECT s.user_id FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > now() AND u.active`, hashToken(token)).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNoSession
	}
	return id, err
}

func (s *Sessions) Delete(ctx context.Context, token string) error {
	_, err := s.pool.Exec(ctx, "DELETE FROM sessions WHERE token_hash = $1", hashToken(token))
	return err
}

func (s *Sessions) DeleteByUser(ctx context.Context, userID string) error {
	_, err := s.pool.Exec(ctx, "DELETE FROM sessions WHERE user_id = $1", userID)
	return err
}
