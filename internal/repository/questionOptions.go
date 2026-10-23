package repository

import (
	"database/sql"
	"log"
	"skillsprint_back/internal/model"
)

func GetQuestionOptions(db *sql.DB, questionID int64) ([]model.QuestionOptions, error) {
	questionOptions := make([]model.QuestionOptions, 0)
	row, err := db.Query(
		`SELECT id, question_id, text, is_correct, position
				FROM public.question_options
				WHERE question_id = $1
				ORDER BY position`, questionID)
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
func QuestionOptionsCheck(db *sql.DB, questionID int64, optionID int64) (bool, error) {
	var isCorrect bool
	err := db.QueryRow(
		`	SELECT is_correct
				FROM public.question_options
				WHERE question_id = $1 AND id = $2`, questionID, optionID).Scan(&isCorrect)
	if err != nil {
		return false, err
	}
	return isCorrect, nil
}
