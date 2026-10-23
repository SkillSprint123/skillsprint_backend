package repository

import (
	"context"
	"database/sql"
	"skillsprint_back/internal/interview"
	"skillsprint_back/internal/model"
)

func (s Store) StartInterview(ctx context.Context, u model.User, g model.GoalInput, mode string, questions []string) (model.InterviewSession, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return model.InterviewSession{}, err
	}
	defer tx.Rollback()
	var id int64
	err = tx.QueryRowContext(ctx, `INSERT INTO interview_sessions(user_id,role,current_level,target_level,mode) VALUES($1,$2,$3,$4,$5) RETURNING id`, u.ID, g.Role, g.CurrentLevel, g.TargetLevel, mode).Scan(&id)
	if err != nil {
		return model.InterviewSession{}, err
	}
	for i, q := range questions {
		if _, err = tx.ExecContext(ctx, `INSERT INTO interview_questions(session_id,position,text) VALUES($1,$2,$3)`, id, i+1, q); err != nil {
			return model.InterviewSession{}, err
		}
	}
	if err = tx.Commit(); err != nil {
		return model.InterviewSession{}, err
	}
	return s.Interview(ctx, u, id)
}
func (s Store) Interview(ctx context.Context, u model.User, id int64) (model.InterviewSession, error) {
	var p model.InterviewSession
	p.Questions = []model.InterviewQuestion{}
	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return p, err
	}
	defer tx.Rollback()
	err = tx.QueryRowContext(ctx, `SELECT id,role,current_level,target_level,mode,status,started_at,completed_at FROM interview_sessions WHERE id=$1 AND user_id=$2`, id, u.ID).Scan(&p.ID, &p.Role, &p.CurrentLevel, &p.TargetLevel, &p.Mode, &p.Status, &p.StartedAt, &p.CompletedAt)
	if err != nil {
		return p, normalizeError(err)
	}
	rows, err := tx.QueryContext(ctx, `SELECT id,position,text,answer,feedback,score,answered_at FROM interview_questions WHERE session_id=$1 ORDER BY position`, id)
	if err != nil {
		return p, err
	}
	defer rows.Close()
	totalScore, scored := 0, 0
	for rows.Next() {
		var q model.InterviewQuestion
		if err = rows.Scan(&q.ID, &q.Position, &q.Text, &q.Answer, &q.Feedback, &q.Score, &q.AnsweredAt); err != nil {
			return p, err
		}
		p.TotalQuestions++
		if q.Answer != nil {
			p.AnsweredQuestions++
		} else if p.CurrentPosition == 0 {
			p.CurrentPosition = q.Position
		}
		if q.Score != nil {
			totalScore += *q.Score
			scored++
		}
		p.Questions = append(p.Questions, q)
	}
	if err = rows.Err(); err != nil {
		return p, err
	}
	rows.Close()
	if scored > 0 {
		avg := float64(totalScore) / float64(scored)
		p.AverageScore = &avg
	}
	return p, tx.Commit()
}
func (s Store) AnswerInterview(ctx context.Context, u model.User, id, qid int64, answer string, provider func(string) interview.Provider) (model.InterviewSession, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return model.InterviewSession{}, err
	}
	defer tx.Rollback()
	var status, mode string
	err = tx.QueryRowContext(ctx, `SELECT status,mode FROM interview_sessions WHERE id=$1 AND user_id=$2 FOR UPDATE`, id, u.ID).Scan(&status, &mode)
	if err != nil {
		return model.InterviewSession{}, normalizeError(err)
	}
	var question string
	var oldAnswer *string
	err = tx.QueryRowContext(ctx, `SELECT text,answer FROM interview_questions WHERE id=$1 AND session_id=$2`, qid, id).Scan(&question, &oldAnswer)
	if err != nil {
		return model.InterviewSession{}, normalizeError(err)
	}
	if oldAnswer != nil {
		if *oldAnswer != answer {
			return model.InterviewSession{}, ErrConflict
		}
		if err = tx.Commit(); err != nil {
			return model.InterviewSession{}, err
		}
		return s.Interview(ctx, u, id)
	}
	if status != "active" {
		return model.InterviewSession{}, ErrConflict
	}
	var next int64
	if err = tx.QueryRowContext(ctx, `SELECT id FROM interview_questions WHERE session_id=$1 AND answer IS NULL ORDER BY position LIMIT 1`, id).Scan(&next); err != nil {
		return model.InterviewSession{}, normalizeError(err)
	}
	if next != qid {
		return model.InterviewSession{}, ErrConflict
	}
	p := provider(mode)
	if p == nil {
		return model.InterviewSession{}, interview.ErrUnavailable
	}
	// Keep the row lock during evaluation: simultaneous retries cannot trigger
	// duplicate paid calls or advance the interview twice. HTTP deadline bounds it.
	evaluation, err := p.Evaluate(ctx, question, answer)
	if err != nil {
		return model.InterviewSession{}, err
	}
	_, err = tx.ExecContext(ctx, `UPDATE interview_questions SET answer=$2,feedback=$3,score=$4,answered_at=NOW() WHERE id=$1`, qid, answer, evaluation.Feedback, evaluation.Score)
	if err != nil {
		return model.InterviewSession{}, err
	}
	_, err = tx.ExecContext(ctx, `UPDATE interview_sessions SET status='completed',completed_at=NOW() WHERE id=$1 AND NOT EXISTS(SELECT 1 FROM interview_questions WHERE session_id=$1 AND answer IS NULL)`, id)
	if err != nil {
		return model.InterviewSession{}, err
	}
	if err = tx.Commit(); err != nil {
		return model.InterviewSession{}, err
	}
	return s.Interview(ctx, u, id)
}
