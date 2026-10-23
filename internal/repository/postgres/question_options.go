package postgres

import (
	"context"
	"database/sql"
	"log"

	"skillsprint_back/internal/model"
	"skillsprint_back/internal/repository/postgres/query"
)

func (s Store) QuestionOptions(ctx context.Context, questionID int64) ([]model.QuestionOptions, error) {
	questionOptions := make([]model.QuestionOptions, 0)
	row, err := s.DB.QueryContext(ctx,
		query.ListQuestionOptions, questionID)
	if err != nil {
		return nil, err
	}
	defer func(row *sql.Rows) {
		err := row.Close()
		if err != nil {
			log.Printf("failed to close rows: %v", err)
		}
	}(row)

	for row.Next() {
		var option model.QuestionOptions
		err := row.Scan(&option.ID, &option.QuestionID, &option.Text, &option.IsCorrect, &option.Position)
		if err != nil {
			return nil, err
		}

		questionOptions = append(questionOptions, option)
	}
	if err := row.Err(); err != nil {
		return nil, err
	}
	return questionOptions, nil
}
