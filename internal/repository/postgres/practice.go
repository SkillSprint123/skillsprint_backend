package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"

	"skillsprint_back/internal/interview"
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
	type storedReview struct {
		explanation *string
		topic       string
		sourceIDs   []byte
		selection   []byte
	}
	var reviews []storedReview
	for rows.Next() {
		var q model.PracticeQuestion
		var review storedReview
		if err = rows.Scan(&q.ID, &q.Text, &q.Topic, &q.Difficulty, &q.Position, &q.SelectedOptionID, &q.IsCorrect,
			&review.explanation, &review.topic, &review.sourceIDs, &review.selection); err != nil {
			rows.Close()
			return p, err
		}
		q.Answered = q.IsCorrect != nil
		q.Multiple = review.explanation != nil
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
		reviews = append(reviews, review)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return p, err
	}
	for i := range p.Questions {
		q := &p.Questions[i]
		opts, e := listPracticeOptions(ctx, tx, q.ID)
		if e != nil {
			return p, e
		}
		q.Options = make([]model.QuestionOptions, 0, len(opts))
		for _, option := range opts {
			q.Options = append(q.Options, option.QuestionOptions)
		}
		if saved := reviews[i]; saved.explanation != nil && q.Answered {
			var selection []int64
			if err = json.Unmarshal(saved.selection, &selection); err != nil {
				return p, err
			}
			review, err := reviewPracticeSelection(opts, selection, *saved.explanation)
			if err != nil {
				return p, err
			}
			review.Topic = saved.topic
			if err = addPracticeReviewMaterials(ctx, tx, u.ID, &review, q.Text, q.Topic, saved.sourceIDs); err != nil {
				return p, err
			}
			q.Review = &review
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
		var oldOption *int64
		var oldCorrect bool
		err = tx.QueryRowContext(ctx, query.GetPracticeAnswer, *sid, qid).Scan(&oldOption, &oldCorrect)
		if err == nil {
			if oldOption == nil || *oldOption != oid {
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

func (s Store) StartGeneratedPractice(ctx context.Context, u model.User, topic, difficulty string,
	questions []model.GeneratedPracticeQuestion) (model.PracticeSession, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return model.PracticeSession{}, err
	}
	defer tx.Rollback()
	var id int64
	if err = tx.QueryRowContext(ctx, query.CreatePractice, u.ID).Scan(&id); err != nil {
		return model.PracticeSession{}, err
	}
	for pos, q := range questions {
		var qid int64
		if err = tx.QueryRowContext(ctx, query.CreateGeneratedQuestion,
			q.Text, topic, difficulty, id, q.Explanation, q.ReviewTopic, q.SourceIDs).Scan(&qid); err != nil {
			return model.PracticeSession{}, err
		}
		for i, option := range q.Options {
			if _, err = tx.ExecContext(ctx, query.CreateGeneratedOption, qid, option.Text,
				*option.Correct, i+1, option.Explanation); err != nil {
				return model.PracticeSession{}, err
			}
		}
		if _, err = tx.ExecContext(ctx, query.InsertPracticeQuestion, id, qid, pos+1); err != nil {
			return model.PracticeSession{}, err
		}
	}
	if err = tx.Commit(); err != nil {
		return model.PracticeSession{}, err
	}
	return s.Practice(ctx, u, id)
}

func (s Store) CheckPracticeSelection(ctx context.Context, u model.User, sid, qid int64, selection []int64) (model.PracticeReview, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return model.PracticeReview{}, err
	}
	defer tx.Rollback()
	var status, explanation, text, topic, reviewTopic string
	if err = tx.QueryRowContext(ctx, query.LockPractice, sid, u.ID).Scan(&status); err != nil {
		return model.PracticeReview{}, normalizeError(err)
	}
	var sourceIDs, saved []byte
	if err = tx.QueryRowContext(ctx, query.GetGeneratedAnswer, sid, qid).Scan(&explanation, &text, &topic, &reviewTopic, &sourceIDs, &saved); err != nil {
		return model.PracticeReview{}, normalizeError(err)
	}
	if saved != nil {
		var oldSelection []int64
		if err = json.Unmarshal(saved, &oldSelection); err != nil {
			return model.PracticeReview{}, err
		}
		if !slices.Equal(oldSelection, selection) {
			return model.PracticeReview{}, repository.ErrConflict
		}
	} else {
		if status != "active" {
			return model.PracticeReview{}, repository.ErrConflict
		}
		var next int64
		if err = tx.QueryRowContext(ctx, query.NextPracticeQuestion, sid).Scan(&next); err != nil {
			return model.PracticeReview{}, normalizeError(err)
		}
		if next != qid {
			return model.PracticeReview{}, repository.ErrConflict
		}
	}
	options, err := listPracticeOptions(ctx, tx, qid)
	if err != nil {
		return model.PracticeReview{}, err
	}
	review, err := reviewPracticeSelection(options, selection, explanation)
	if err != nil {
		return model.PracticeReview{}, err
	}
	review.Topic = reviewTopic
	if err = addPracticeReviewMaterials(ctx, tx, u.ID, &review, text, topic, sourceIDs); err != nil {
		return model.PracticeReview{}, err
	}
	if saved == nil {
		if _, err = tx.ExecContext(ctx, query.InsertPracticeSelection, u.ID, qid, selection, review.IsCorrect, sid); err != nil {
			return model.PracticeReview{}, normalizeError(err)
		}
		if _, err = tx.ExecContext(ctx, query.CompletePractice, sid); err != nil {
			return model.PracticeReview{}, err
		}
	}
	return review, tx.Commit()
}

func (s Store) SavePracticeReviewTask(ctx context.Context, u model.User, sessionID, questionID int64) (int64, error) {
	var topic string
	if err := s.DB.QueryRowContext(ctx, query.GetMissedPracticeTopic, sessionID, u.ID, questionID).Scan(&topic); err != nil {
		return 0, normalizeError(err)
	}
	return s.saveReviewTask(ctx, u, topic)
}

func addPracticeReviewMaterials(ctx context.Context, tx *sql.Tx, userID int64, review *model.PracticeReview, question, practiceTopic string, sourceIDs []byte) error {
	var ids []string
	if sourceIDs != nil {
		if err := json.Unmarshal(sourceIDs, &ids); err != nil {
			return err
		}
	}
	review.Sources = interview.PracticeDocumentation(question, review.Topic, practiceTopic, ids)
	if review.IsCorrect {
		return nil
	}
	err := tx.QueryRowContext(ctx, query.GetReviewTaskID, userID, reviewTaskKey(review.Topic)).Scan(&review.PlanTaskID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	return err
}

type practiceOption struct {
	model.QuestionOptions
	explanation string
}

func listPracticeOptions(ctx context.Context, tx *sql.Tx, id int64) ([]practiceOption, error) {
	rows, err := tx.QueryContext(ctx, query.ListPracticeOptions, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var options []practiceOption
	for rows.Next() {
		var option practiceOption
		if err = rows.Scan(&option.ID, &option.QuestionID, &option.Text, &option.Position, &option.IsCorrect, &option.explanation); err != nil {
			return nil, err
		}
		options = append(options, option)
	}
	return options, rows.Err()
}

func reviewPracticeSelection(options []practiceOption, selection []int64, explanation string) (model.PracticeReview, error) {
	review := model.PracticeReview{IsCorrect: true, Explanation: explanation, Options: make([]model.PracticeOptionReview, 0, len(options))}
	matched := 0
	for _, option := range options {
		selected := slices.Contains(selection, option.ID)
		if selected {
			matched++
		}
		review.IsCorrect = review.IsCorrect && selected == option.IsCorrect
		review.Options = append(review.Options, model.PracticeOptionReview{
			OptionID: option.ID, Selected: selected, IsCorrect: option.IsCorrect, Explanation: option.explanation,
		})
	}
	if matched != len(selection) {
		return model.PracticeReview{}, repository.ErrInvalid
	}
	return review, nil
}
