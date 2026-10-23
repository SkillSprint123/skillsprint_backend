package repository

import (
	"database/sql"
	"errors"
	"skillsprint_back/internal/model"
)

var ErrQuestionNotFound = errors.New("question not found")

func GetQuestionbyID(db *sql.DB, id int64) (model.Question, error) {
	var question model.Question
	err := db.QueryRow(
		`SELECT id, text, topic, difficulty
				FROM public.questions
				WHERE id = $1`,
		id,
	).Scan(
		&question.ID,
		&question.Text,
		&question.Topic,
		&question.Difficulty,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Question{}, ErrQuestionNotFound
	}

	if err != nil {
		return model.Question{}, err
	}
	return question, nil
}

func GetQuestions(db *sql.DB, topic string) ([]model.Question, error) {
	rows, err := db.Query(`
	SELECT id, text, topic, difficulty 
	FROM public.questions
	WHERE topic = $1 OR $1 = ''
	ORDER BY id`, topic)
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

func CreateQuestion(db *sql.DB, question *model.Question) (model.Question, error) {
	err := db.QueryRow(
		`INSERT INTO public.questions (text, topic, difficulty)
				VALUES ($1, $2, $3)
				RETURNING id`,
		question.Text,
		question.Topic,
		question.Difficulty,
	).Scan(&question.ID)
	if err != nil {
		return model.Question{}, err
	}
	return *question, nil
}

func UpdateQuestion(db *sql.DB, id int64, question *model.Question) (model.Question, error) {
	err := db.QueryRow(
		`UPDATE public.questions
				SET text = $1, topic = $2, difficulty = $3
				WHERE id = $4
				RETURNING id, text, topic, difficulty
				`,
		question.Text,
		question.Topic,
		question.Difficulty,
		id,
	).Scan(&question.ID, &question.Text, &question.Topic, &question.Difficulty)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Question{}, ErrQuestionNotFound
	}
	if err != nil {
		return model.Question{}, err
	}
	return *question, nil
}

func DeleteQuestion(db *sql.DB, id int64) error {
	result, err := db.Exec(`DELETE FROM public.questions WHERE id = $1`, id)
	if err != nil {
		return normalizeError(err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrQuestionNotFound
	}
	return nil
}
