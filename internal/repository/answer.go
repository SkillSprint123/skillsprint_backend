package repository

import (
	"database/sql"
	"skillsprint_back/internal/model"
)

func CreateAnswerAttempt(db *sql.DB, attempt model.AnswerAttempt) (model.AnswerAttempt, error) {
	err := db.QueryRow(
		`INSERT INTO public.answer_attempts (question_id, option_id, is_correct)
	VALUES($1, $2, $3) RETURNING
	id, answered_at
	`, attempt.QuestionID, attempt.OptionID, attempt.IsCorrect).Scan(
		&attempt.ID, &attempt.AnsweredAt)
	if err != nil {
		return model.AnswerAttempt{}, err
	}
	return attempt, nil
}

func CountAnswerAttempts(db *sql.DB, userID int64) (int, int, error) {
	var totalAttempts, correctAttempts int
	err := db.QueryRow(`
	SELECT COUNT(*) AS total_attempts, 
	       COUNT(*) FILTER(WHERE is_correct) AS correct_attempts
	FROM public.answer_attempts WHERE user_id=$1`, userID).Scan(
		&totalAttempts, &correctAttempts)
	if err != nil {
		return totalAttempts, correctAttempts, err
	}
	return totalAttempts, correctAttempts, nil
}
