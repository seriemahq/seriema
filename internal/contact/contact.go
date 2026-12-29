// Package contact keeps how each person wants to be reached.
package contact

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"math/big"
	"net/mail"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/limits"
	"github.com/seriemahq/seriema/internal/notify"
)

var (
	ErrInvalid = errors.New("invalid contact or rule")
	ErrBadCode = errors.New("wrong or expired code")
)

var kinds = []string{"email", "telegram", "slack", "sms", "voice"}

type Method struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	Address  string `json:"address"`
	Verified bool   `json:"verified"`
	// Stopped means the person asked, by SMS or on a call, for silence.
	Stopped bool `json:"stopped"`
}

type Rule struct {
	ContactID    string `json:"contactId"`
	DelayMinutes int    `json:"delayMinutes"`
}

type Settings struct {
	Methods       []Method `json:"methods"`
	Rules         []Rule   `json:"rules"`
	NotifyChanges bool     `json:"notifyChanges"`
}

type Delivery struct {
	Provider, Address string
	DelayMinutes      int
}

// Querier is satisfied by both the pool and a transaction.
type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type Store struct{ pool *pgxpool.Pool }

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func newCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n), nil
}

func digest(id, code string) []byte { sum := sha256.Sum256([]byte(id + ":" + code)); return sum[:] }

func (s *Store) Add(ctx context.Context, userID, kind, address string) (string, string, error) {
	address = strings.TrimSpace(address)
	if !slices.Contains(kinds, kind) || address == "" || len(address) > 254 {
		return "", "", ErrInvalid
	}
	if kind == "email" {
		if a, err := mail.ParseAddress(address); err != nil || a.Address != address {
			return "", "", ErrInvalid
		}
	}
	if (kind == "sms" || kind == "voice") && !notify.Phone(address) {
		return "", "", ErrInvalid
	}
	if err := limits.Room(ctx, s.pool, "contactsPerUser", "SELECT count(*) FROM contact_methods WHERE user_id = $1", userID); err != nil {
		return "", "", err
	}
	var id string
	err := s.pool.QueryRow(ctx, "INSERT INTO contact_methods (user_id, kind, address) VALUES ($1,$2,$3) RETURNING id",
		userID, kind, address).Scan(&id)
	if err != nil {
		return "", "", directory.Translate(err)
	}
	_, code, err := s.NewCode(ctx, userID, id)
	return id, code, err
}

// NewCode replaces the verification code and resets the attempts.
func (s *Store) NewCode(ctx context.Context, userID, id string) (Method, string, error) {
	code, err := newCode()
	if err != nil {
		return Method{}, "", err
	}
	m := Method{ID: id}
	err = s.pool.QueryRow(ctx, `UPDATE contact_methods SET code_hash = $3, attempts = 0,
		code_expires_at = now() + interval '10 minutes' WHERE id = $1 AND user_id = $2
		RETURNING kind, address, verified_at IS NOT NULL, stopped_at IS NOT NULL`, id, userID, digest(id, code)).
		Scan(&m.Kind, &m.Address, &m.Verified, &m.Stopped)
	return m, code, directory.Translate(err)
}

func (s *Store) Verify(ctx context.Context, userID, id, code string, now time.Time) error {
	// The attempt is counted by the same statement that reads the hash.
	var want []byte
	err := s.pool.QueryRow(ctx, `UPDATE contact_methods SET attempts = attempts + 1
		WHERE id = $1 AND user_id = $2 AND attempts < 5 AND code_expires_at > $3 RETURNING code_hash`,
		id, userID, now).Scan(&want)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrBadCode
	}
	if err != nil {
		return err
	}
	if subtle.ConstantTimeCompare(want, digest(id, code)) != 1 {
		return ErrBadCode
	}
	_, err = s.pool.Exec(ctx, "UPDATE contact_methods SET verified_at = now(), stopped_at = NULL, code_hash = NULL, code_expires_at = NULL WHERE id = $1", id)
	return err
}

func (s *Store) Delete(ctx context.Context, userID, id string) error {
	tag, err := s.pool.Exec(ctx, "DELETE FROM contact_methods WHERE id = $1 AND user_id = $2", id, userID)
	if err == nil && tag.RowsAffected() == 0 {
		return directory.ErrNotFound
	}
	return err
}

func (s *Store) Get(ctx context.Context, userID string) (Settings, error) {
	var out Settings
	if err := s.pool.QueryRow(ctx, "SELECT notify_changes FROM users WHERE id = $1", userID).Scan(&out.NotifyChanges); err != nil {
		return out, directory.Translate(err)
	}
	rows, err := s.pool.Query(ctx, `SELECT id, kind, address, verified_at IS NOT NULL, stopped_at IS NOT NULL FROM contact_methods
		WHERE user_id = $1 ORDER BY id`, userID)
	if err != nil {
		return out, err
	}
	if out.Methods, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Method]); err != nil {
		return out, err
	}
	rows, err = s.pool.Query(ctx, `SELECT contact_id, delay_minutes FROM notification_rules
		WHERE user_id = $1 ORDER BY delay_minutes, id`, userID)
	if err != nil {
		return out, err
	}
	out.Rules, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Rule])
	return out, err
}

// SaveRules replaces the rules. Only the person's own verified contacts are accepted.
func (s *Store) SaveRules(ctx context.Context, userID string, rules []Rule, notifyChanges bool) error {
	return directory.Translate(pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "UPDATE users SET notify_changes = $2 WHERE id = $1", userID, notifyChanges); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM notification_rules WHERE user_id = $1", userID); err != nil {
			return err
		}
		max, err := limits.Of(ctx, tx, "rulesPerUser")
		if err != nil {
			return err
		}
		if len(rules) > max {
			return limits.ErrReached
		}
		for _, r := range rules {
			if r.DelayMinutes < 0 || r.DelayMinutes > 1440 {
				return ErrInvalid
			}
			tag, err := tx.Exec(ctx, `INSERT INTO notification_rules (user_id, contact_id, delay_minutes)
				SELECT $1, id, $3 FROM contact_methods
				WHERE id::text = $2 AND user_id = $1 AND verified_at IS NOT NULL`, userID, r.ContactID, r.DelayMinutes)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return ErrInvalid
			}
		}
		return nil
	}))
}

// Stop silences, or restores, one channel of a phone number.
func (s *Store) Stop(ctx context.Context, kind, address string, stop bool) error {
	_, err := s.pool.Exec(ctx, `UPDATE contact_methods SET stopped_at = CASE WHEN $3 THEN now() END
		WHERE kind = $1 AND address = $2`, kind, address, stop)
	return err
}

// Language is that of the person who owns a verified number.
func (s *Store) Language(ctx context.Context, number string) (string, error) {
	var lang string
	err := s.pool.QueryRow(ctx, `SELECT u.language FROM contact_methods c JOIN users u ON u.id = c.user_id
		WHERE c.address = $1 AND c.kind IN ('sms', 'voice') AND c.verified_at IS NOT NULL LIMIT 1`, number).Scan(&lang)
	return lang, directory.Translate(err)
}

// Plan says where and when to notify a person. An inactive person gets nothing.
func (s *Store) Plan(ctx context.Context, q Querier, userID string) (string, []Delivery, error) {
	var lang, email string
	err := q.QueryRow(ctx, "SELECT language, email FROM users WHERE id = $1 AND active", userID).Scan(&lang, &email)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil, nil
	}
	if err != nil {
		return "", nil, err
	}
	rows, err := q.Query(ctx, `SELECT c.kind, c.address, r.delay_minutes FROM notification_rules r
		JOIN contact_methods c ON c.id = r.contact_id WHERE r.user_id = $1 AND c.stopped_at IS NULL ORDER BY r.delay_minutes, r.id`, userID)
	if err != nil {
		return "", nil, err
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Delivery])
	if err == nil && len(out) == 0 {
		out = []Delivery{{Provider: "email", Address: email}}
	}
	return lang, out, err
}

// WithoutRules returns which of these people depend on the safety net.
func (s *Store) WithoutRules(ctx context.Context, ids []string) ([]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT u.id::text FROM users u WHERE u.id::text = ANY($1)
		AND NOT EXISTS (SELECT 1 FROM notification_rules r WHERE r.user_id = u.id)`, ids)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}
