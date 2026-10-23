package repository

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"skillsprint_back/internal/model"
)

var (
	ErrNotFound = errors.New("Resource not found")
	ErrConflict = errors.New("Resource conflicts with current state")
	ErrInvalid  = errors.New("Invalid request")
)

type Store struct{ DB *sql.DB }

func normalizeError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) && (pg.Code == "23503" || pg.Code == "23505") {
		return ErrConflict
	}
	return err
}
func TokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
func (s Store) User(ctx context.Context, id int64, token string) (model.User, error) {
	var u model.User
	var err error
	if token != "" {
		err = s.DB.QueryRowContext(ctx, `SELECT u.id,u.name,u.headline,u.timezone,u.is_admin FROM users u JOIN api_tokens t ON t.user_id=u.id WHERE t.token_hash=$1`, TokenHash(token)).Scan(&u.ID, &u.Name, &u.Headline, &u.Timezone, &u.IsAdmin)
	} else {
		err = s.DB.QueryRowContext(ctx, `SELECT id,name,headline,timezone,is_admin FROM users WHERE id=$1`, id).Scan(&u.ID, &u.Name, &u.Headline, &u.Timezone, &u.IsAdmin)
	}
	return u, normalizeError(err)
}
func Location(u model.User) *time.Location {
	loc, err := time.LoadLocation(u.Timezone)
	if err != nil {
		return time.UTC
	}
	return loc
}
func Percent(n, d int) float64 {
	if d == 0 {
		return 0
	}
	return float64(n) * 100 / float64(d)
}

// ProvisionUser is an explicit local administration operation, not a public registration endpoint.
func (s Store) ProvisionUser(ctx context.Context, name, token string, admin bool) (int64, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var id int64
	err = tx.QueryRowContext(ctx, `SELECT user_id FROM api_tokens WHERE token_hash=$1`, TokenHash(token)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		if err = tx.QueryRowContext(ctx, `INSERT INTO users(name,is_admin) VALUES($1,$2) RETURNING id`, name, admin).Scan(&id); err != nil {
			return 0, err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO api_tokens(token_hash,user_id) VALUES($1,$2)`, TokenHash(token), id); err != nil {
			return 0, err
		}
	} else if err != nil {
		return 0, err
	}
	return id, tx.Commit()
}
