package postgres

import (
	"context"
	"database/sql"
	"errors"

	"skillsprint_back/internal/model"
	"skillsprint_back/internal/repository"
	"skillsprint_back/internal/repository/postgres/query"
)

func (s Store) StartPractice(ctx context.Context, u model.User, topic, difficulty string, count int) (model.PracticeSession, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return model.PracticeSession{}, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, query.SelectPracticeQuestions, topic, difficulty, u.ID, count)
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
		return model.PracticeSession{}, repository.ErrNotFound
	}
	var id int64
	if err = tx.QueryRowContext(ctx, query.CreatePractice, u.ID).Scan(&id); err != nil {
		return model.PracticeSession{}, err
	}
	for pos, qid := range ids {
		if _, err = tx.ExecContext(ctx, query.InsertPracticeQuestion, id, qid, pos+1); err != nil {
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
	err = tx.QueryRowContext(ctx, query.GetPractice, id, u.ID).Scan(&p.ID, &p.Status, &p.StartedAt, &p.CompletedAt)
	if err != nil {
		return p, normalizeError(err)
	}
	rows, err := tx.QueryContext(ctx, query.ListPracticeQuestions, id)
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
		opts, e := tx.QueryContext(ctx, query.ListPracticeOptions, p.Questions[i].ID)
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
		if err = tx.QueryRowContext(ctx, query.LockPractice, *sid, u.ID).Scan(&status); err != nil {
			return false, normalizeError(err)
		}
		var oldOption int64
		var oldCorrect bool
		err = tx.QueryRowContext(ctx, query.GetPracticeAnswer, *sid, qid).Scan(&oldOption, &oldCorrect)
		if err == nil {
			if oldOption != oid {
				return false, repository.ErrConflict
			}
			return oldCorrect, tx.Commit()
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return false, err
		}
		if status != "active" {
			return false, repository.ErrConflict
		}
		var next int64
		err = tx.QueryRowContext(ctx, query.NextPracticeQuestion, *sid).Scan(&next)
		if err != nil {
			return false, normalizeError(err)
		}
		if next != qid {
			return false, repository.ErrConflict
		}
	}
	var correct bool
	err = tx.QueryRowContext(ctx, query.CheckOption, qid, oid).Scan(&correct)
	if err != nil {
		return false, normalizeError(err)
	}
	if _, err = tx.ExecContext(ctx, query.InsertAnswerAttempt, u.ID, qid, oid, correct, sid); err != nil {
		return false, normalizeError(err)
	}
	if sid != nil {
		_, err = tx.ExecContext(ctx, query.CompletePractice, *sid)
		if err != nil {
			return false, err
		}
	}
	return correct, tx.Commit()
}
