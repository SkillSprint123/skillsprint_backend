package postgres

import (
	"context"

	"skillsprint_back/internal/repository/postgres/query"
)

func (s Store) CountAnswerAttempts(ctx context.Context, userID int64) (int, int, error) {
	var totalAttempts, correctAttempts int
	err := s.DB.QueryRowContext(ctx, query.CountAnswerAttempts, userID).Scan(
		&totalAttempts, &correctAttempts)
	if err != nil {
		return totalAttempts, correctAttempts, err
	}
	return totalAttempts, correctAttempts, nil
}
