package repository

import (
	"context"
	"database/sql"
	"errors"

	"skillsprint_back/internal/model"
)

func (s Store) StartPractice(ctx context.Context, u model.User, topic, difficulty string, count int) (model.PracticeSession, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return model.PracticeSession{}, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT q.id FROM questions q WHERE ($1='' OR q.topic=$1) AND ($2='' OR q.difficulty=$2)
 AND EXISTS(SELECT 1 FROM question_options o WHERE o.question_id=q.id)
 ORDER BY (SELECT COUNT(*) FROM answer_attempts a WHERE a.user_id=$3 AND a.question_id=q.id),q.id LIMIT $4`, topic, difficulty, u.ID, count)
	if err != nil {
		return model.PracticeSession{}, err
	}
	ids := []int64{}
	for rows.Next() {
		var id int64
		if err = rows.Scan(&id); err != nil {
			rows.Close()
			return model.PracticeSession{}, err
		}
		ids = append(ids, id)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return model.PracticeSession{}, err
	}
	if len(ids) == 0 {
		return model.PracticeSession{}, ErrNotFound
	}
	var id int64
	if err = tx.QueryRowContext(ctx, `INSERT INTO practice_sessions(user_id) VALUES($1) RETURNING id`, u.ID).Scan(&id); err != nil {
		return model.PracticeSession{}, err
	}
	for pos, qid := range ids {
		if _, err = tx.ExecContext(ctx, `INSERT INTO practice_session_questions(session_id,question_id,position) VALUES($1,$2,$3)`, id, qid, pos+1); err != nil {
			return model.PracticeSession{}, err
		}
	}
	if err = tx.Commit(); err != nil {
		return model.PracticeSession{}, err
	}
	return s.Practice(ctx, u, id)
}
func (s Store) Practice(ctx context.Context, u model.User, id int64) (model.PracticeSession, error) {
	var p model.PracticeSession
	p.Questions = []model.PracticeQuestion{}
	// One snapshot avoids a completed session paired with stale answer counters.
	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return p, err
	}
	defer tx.Rollback()
	err = tx.QueryRowContext(ctx, `SELECT id,status,started_at,completed_at FROM practice_sessions WHERE id=$1 AND user_id=$2`, id, u.ID).Scan(&p.ID, &p.Status, &p.StartedAt, &p.CompletedAt)
	if err != nil {
		return p, normalizeError(err)
	}
	rows, err := tx.QueryContext(ctx, `SELECT q.id,q.text,q.topic,q.difficulty,sq.position,a.option_id,a.is_correct FROM practice_session_questions sq JOIN questions q ON q.id=sq.question_id LEFT JOIN answer_attempts a ON a.session_id=sq.session_id AND a.question_id=sq.question_id WHERE sq.session_id=$1 ORDER BY sq.position`, id)
	if err != nil {
		return p, err
	}
	for rows.Next() {
		var q model.PracticeQuestion
		q.Options = []model.QuestionOptions{}
		if err = rows.Scan(&q.ID, &q.Text, &q.Topic, &q.Difficulty, &q.Position, &q.SelectedOptionID, &q.IsCorrect); err != nil {
			rows.Close()
			return p, err
		}
		q.Answered = q.SelectedOptionID != nil
		p.TotalQuestions++
		if q.Answered {
			p.AnsweredQuestions++
			if *q.IsCorrect {
				p.CorrectAnswers++
			}
		} else if p.CurrentPosition == 0 {
			p.CurrentPosition = q.Position
		}
		p.Questions = append(p.Questions, q)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return p, err
	}
	for i := range p.Questions {
		opts, e := tx.QueryContext(ctx, `SELECT id,question_id,text,position FROM question_options WHERE question_id=$1 ORDER BY position`, p.Questions[i].ID)
		if e != nil {
			return p, e
		}
		for opts.Next() {
			var o model.QuestionOptions
			if e = opts.Scan(&o.ID, &o.QuestionID, &o.Text, &o.Position); e != nil {
				opts.Close()
				return p, e
			}
			p.Questions[i].Options = append(p.Questions[i].Options, o)
		}
		e = opts.Err()
		opts.Close()
		if e != nil {
			return p, e
		}
	}
	return p, tx.Commit()
}

// CheckAnswer locks the session so retries and concurrent answers cannot inflate
// the score. Standalone checks intentionally remain independent attempts.
func (s Store) CheckAnswer(ctx context.Context, u model.User, qid, oid int64, sid *int64) (bool, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	if sid != nil {
		var status string
		if err = tx.QueryRowContext(ctx, `SELECT status FROM practice_sessions WHERE id=$1 AND user_id=$2 FOR UPDATE`, *sid, u.ID).Scan(&status); err != nil {
			return false, normalizeError(err)
		}
		var oldOption int64
		var oldCorrect bool
		err = tx.QueryRowContext(ctx, `SELECT option_id,is_correct FROM answer_attempts WHERE session_id=$1 AND question_id=$2`, *sid, qid).Scan(&oldOption, &oldCorrect)
		if err == nil {
			if oldOption != oid {
				return false, ErrConflict
			}
			return oldCorrect, tx.Commit()
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return false, err
		}
		if status != "active" {
			return false, ErrConflict
		}
		var next int64
		err = tx.QueryRowContext(ctx, `SELECT sq.question_id FROM practice_session_questions sq WHERE sq.session_id=$1 AND NOT EXISTS(SELECT 1 FROM answer_attempts a WHERE a.session_id=sq.session_id AND a.question_id=sq.question_id) ORDER BY sq.position LIMIT 1`, *sid).Scan(&next)
		if err != nil {
			return false, normalizeError(err)
		}
		if next != qid {
			return false, ErrConflict
		}
	}
	var correct bool
	err = tx.QueryRowContext(ctx, `SELECT is_correct FROM question_options WHERE question_id=$1 AND id=$2`, qid, oid).Scan(&correct)
	if err != nil {
		return false, normalizeError(err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO answer_attempts(user_id,question_id,option_id,is_correct,session_id) VALUES($1,$2,$3,$4,$5)`, u.ID, qid, oid, correct, sid); err != nil {
		return false, normalizeError(err)
	}
	if sid != nil {
		_, err = tx.ExecContext(ctx, `UPDATE practice_sessions SET status='completed',completed_at=NOW() WHERE id=$1 AND NOT EXISTS(SELECT 1 FROM practice_session_questions sq WHERE sq.session_id=$1 AND NOT EXISTS(SELECT 1 FROM answer_attempts a WHERE a.session_id=$1 AND a.question_id=sq.question_id))`, *sid)
		if err != nil {
			return false, err
		}
	}
	return correct, tx.Commit()
}
