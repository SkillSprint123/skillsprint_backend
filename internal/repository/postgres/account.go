package postgres

import (
	"context"
	"database/sql"

	"skillsprint_back/internal/auth"
	"skillsprint_back/internal/model"
	"skillsprint_back/internal/repository/postgres/query"
)

func (s Store) RegisterAccount(ctx context.Context, name, email, hash, token string) (model.User, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return model.User{}, err
	}
	defer tx.Rollback()
	var u model.User
	err = tx.QueryRowContext(ctx, query.RegisterAccount, name, email, hash).
		Scan(&u.ID, &u.Name, &u.Headline, &u.Timezone, &u.IsAdmin, &u.Email)
	if err != nil {
		return model.User{}, normalizeError(err)
	}
	if err = insertSession(ctx, tx, u.ID, token); err != nil {
		return model.User{}, err
	}
	return u, tx.Commit()
}

func (s Store) AccountByEmail(ctx context.Context, email string) (model.User, string, error) {
	var u model.User
	var hash string
	err := s.DB.QueryRowContext(ctx, query.AccountByEmail, email).
		Scan(&u.ID, &u.Name, &u.Headline, &u.Timezone, &u.IsAdmin, &u.Email, &hash)
	return u, hash, normalizeError(err)
}

func (s Store) BindAccountEmail(ctx context.Context, apiToken, email, hash string) (int64, error) {
	var id int64
	err := s.DB.QueryRowContext(ctx, query.BindAccountEmail, auth.TokenHash(apiToken), email, hash).Scan(&id)
	return id, normalizeError(err)
}

func (s Store) CreateSession(ctx context.Context, userID int64, token string) error {
	return insertSession(ctx, s.DB, userID, token)
}

func insertSession(ctx context.Context, db interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, userID int64, token string) error {
	_, err := db.ExecContext(ctx, query.InsertAccountSession, auth.TokenHash(token), userID, int64(auth.SessionLifetime.Seconds()))
	return err
}

func (s Store) UserBySession(ctx context.Context, token string) (model.User, error) {
	var u model.User
	err := s.DB.QueryRowContext(ctx, query.UserBySession, auth.TokenHash(token)).
		Scan(&u.ID, &u.Name, &u.Headline, &u.Timezone, &u.IsAdmin, &u.Email)
	return u, normalizeError(err)
}

func (s Store) DeleteSession(ctx context.Context, token string) error {
	_, err := s.DB.ExecContext(ctx, query.DeleteAccountSession, auth.TokenHash(token))
	return err
}
