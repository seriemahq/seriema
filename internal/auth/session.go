package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"strings"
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

// Client is what a person sees to tell one of their sessions from another.
type Client struct{ UserAgent, IP string }

func (s *Sessions) Create(ctx context.Context, userID string, from ...Client) (string, error) {
	var c Client
	if len(from) > 0 {
		c = from[0]
	}
	if len(c.UserAgent) > 300 {
		c.UserAgent = c.UserAgent[:300]
	}
	token := rand.Text()
	_, err := s.pool.Exec(ctx, "INSERT INTO sessions (token_hash, user_id, expires_at, user_agent, ip) VALUES ($1,$2,$3,$4,$5)",
		hashToken(token), userID, time.Now().Add(s.TTL), strings.ToValidUTF8(c.UserAgent, ""), c.IP)
	return token, err
}

type Session struct {
	ID         string    `json:"id"`
	CreatedAt  time.Time `json:"createdAt"`
	LastSeenAt time.Time `json:"lastSeenAt"`
	UserAgent  string    `json:"userAgent"`
	IP         string    `json:"ip"`
	Current    bool      `json:"current"`
}

// List returns the live sessions of a person, marking the one holding token.
func (s *Sessions) List(ctx context.Context, userID, token string) ([]Session, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, created_at, last_seen_at, user_agent, ip, token_hash = $2
		FROM sessions WHERE user_id = $1 AND expires_at > now() ORDER BY last_seen_at DESC`, userID, hashToken(token))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Session])
}

// Revoke ends one session of this person; it is not an error if it is gone.
func (s *Sessions) Revoke(ctx context.Context, userID, id string) error {
	_, err := s.pool.Exec(ctx, "DELETE FROM sessions WHERE user_id = $1 AND id = $2", userID, id)
	return err
}

func (s *Sessions) UserID(ctx context.Context, token string) (string, error) {
	var id string
	err := s.pool.QueryRow(ctx, `SELECT s.user_id FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > now() AND u.active`, hashToken(token)).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNoSession
	}
	if err == nil {
		// Once a minute is precise enough and spares a write on every request.
		_, err = s.pool.Exec(ctx, `UPDATE sessions SET last_seen_at = now()
			WHERE token_hash = $1 AND last_seen_at < now() - interval '1 minute'`, hashToken(token))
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
