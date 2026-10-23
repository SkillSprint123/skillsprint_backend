package postgres

import (
	"context"
	"database/sql"
	"errors"

	"skillsprint_back/internal/model"
	"skillsprint_back/internal/repository"
	"skillsprint_back/internal/repository/postgres/query"
)

func (s Store) Question(ctx context.Context, id int64) (model.Question, error) {
	var question model.Question
	err := s.DB.QueryRowContext(ctx,
		query.GetQuestion,
		id,
	).Scan(
		&question.ID,
		&question.Text,
		&question.Topic,
		&question.Difficulty,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Question{}, repository.ErrQuestionNotFound
	}

	if err != nil {
		return model.Question{}, err
	}
	return question, nil
}

func (s Store) Questions(ctx context.Context, topic string) ([]model.Question, error) {
	rows, err := s.DB.QueryContext(ctx, query.ListQuestions, topic)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	questions := []model.Question{}

	for rows.Next() {
		var question model.Question
		err := rows.Scan(
			&question.ID,
			&question.Text,
			&question.Topic,
			&question.Difficulty,
		)
		if err != nil {
			return nil, err
		}
		questions = append(questions, question)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return questions, nil
}

func (s Store) CreateQuestion(ctx context.Context, question *model.Question) (model.Question, error) {
	err := s.DB.QueryRowContext(ctx,
		query.CreateQuestion,
		question.Text,
		question.Topic,
		question.Difficulty,
	).Scan(&question.ID)
	if err != nil {
		return model.Question{}, err
	}
	return *question, nil
}

func (s Store) UpdateQuestion(ctx context.Context, id int64, question *model.Question) (model.Question, error) {
	err := s.DB.QueryRowContext(ctx,
		query.UpdateQuestion,
		question.Text,
		question.Topic,
		question.Difficulty,
		id,
	).Scan(&question.ID, &question.Text, &question.Topic, &question.Difficulty)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Question{}, repository.ErrQuestionNotFound
	}
	if err != nil {
		return model.Question{}, err
	}
	return *question, nil
}

func (s Store) DeleteQuestion(ctx context.Context, id int64) error {
	result, err := s.DB.ExecContext(ctx, query.DeleteQuestion, id)
	if err != nil {
		return normalizeError(err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return repository.ErrQuestionNotFound
	}
	return nil
}
