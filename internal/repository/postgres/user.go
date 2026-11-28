package postgres

import (
	"context"
	"database/sql"
	"errors"

	"skillsprint_back/internal/auth"
	"skillsprint_back/internal/model"
	"skillsprint_back/internal/repository/postgres/query"
)

func (s Store) User(ctx context.Context, id int64, token string) (model.User, error) {
	var u model.User
	var err error
	if token != "" {
		err = s.DB.QueryRowContext(ctx, query.UserByToken, auth.TokenHash(token)).Scan(&u.ID, &u.Name, &u.Headline, &u.Timezone, &u.IsAdmin, &u.Email)
	} else {
		err = s.DB.QueryRowContext(ctx, query.UserByID, id).Scan(&u.ID, &u.Name, &u.Headline, &u.Timezone, &u.IsAdmin, &u.Email)
	}
	return u, normalizeError(err)
}

// ProvisionUser is an explicit local administration operation, not a public registration endpoint.
func (s Store) ProvisionUser(ctx context.Context, name, token string, admin bool) (int64, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, query.LockProvisionToken, auth.TokenHash(token)); err != nil {
		return 0, err
	}
	var id int64
	err = tx.QueryRowContext(ctx, query.UserIDByToken, auth.TokenHash(token)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		if err = tx.QueryRowContext(ctx, query.CreateUser, name, admin).Scan(&id); err != nil {
			return 0, err
		}
		if _, err = tx.ExecContext(ctx, query.InsertToken, auth.TokenHash(token), id); err != nil {
			return 0, err
		}
	} else if err != nil {
		return 0, err
	}
	return id, tx.Commit()
}
