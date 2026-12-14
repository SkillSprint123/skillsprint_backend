package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"

	"skillsprint_back/internal/interview"
	"skillsprint_back/internal/model"
	"skillsprint_back/internal/repository"
	"skillsprint_back/internal/repository/postgres/query"
)

func (s Store) InterviewPreparation(ctx context.Context, u model.User, includeTasks bool) (*model.GoalSettings, []model.InterviewTask, error) {
	rows, err := s.DB.QueryContext(ctx, query.GetInterviewPreparation, u.ID, includeTasks)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var goal *model.GoalSettings
	var tasks []model.InterviewTask
	var settings model.GoalSettings
	for rows.Next() {
		var topic, title sql.NullString
		err := rows.Scan(&settings.Role, &settings.CurrentLevel, &settings.TargetLevel,
			&settings.InterviewDate, &settings.DailyMinutes, &topic, &title)
		if err != nil {
			return nil, nil, err
		}
		goal = &settings
		if topic.Valid {
			tasks = append(tasks, model.InterviewTask{Topic: topic.String, Title: title.String})
		}
	}
	return goal, tasks, rows.Err()
}

func (s Store) StartInterview(ctx context.Context, u model.User, g model.GoalSettings, mode string, questions []string) (model.InterviewSession, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return model.InterviewSession{}, err
	}
	defer tx.Rollback()
	var id int64
	err = tx.QueryRowContext(ctx, query.CreateInterview, u.ID, g.Role, g.CurrentLevel, g.TargetLevel, mode).Scan(&id)
	if err != nil {
		return model.InterviewSession{}, err
	}
	for i, q := range questions {
		if _, err = tx.ExecContext(ctx, query.InsertInterviewQuestion, id, i+1, q); err != nil {
			return model.InterviewSession{}, err
		}
	}
	if err = tx.Commit(); err != nil {
		return model.InterviewSession{}, err
	}
	return s.Interview(ctx, u, id)
}

func (s Store) Interview(ctx context.Context, u model.User, id int64) (model.InterviewSession, error) {
	return s.readInterview(ctx, query.GetInterview, id, u.ID)
}

func (s Store) LatestInterview(ctx context.Context, u model.User) (model.InterviewSession, error) {
	return s.readInterview(ctx, query.GetLatestInterview, u.ID)
}

func (s Store) readInterview(ctx context.Context, statement string, args ...any) (model.InterviewSession, error) {
	var p model.InterviewSession
	p.Questions = []model.InterviewQuestion{}
	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return p, err
	}
	defer tx.Rollback()
	err = tx.QueryRowContext(ctx, statement, args...).Scan(&p.ID, &p.Role, &p.CurrentLevel, &p.TargetLevel, &p.Mode, &p.Status, &p.StartedAt, &p.CompletedAt)
	if err != nil {
		return p, normalizeError(err)
	}
	rows, err := tx.QueryContext(ctx, query.ListInterviewQuestions, p.ID)
	if err != nil {
		return p, err
	}
	defer rows.Close()
	totalScore, scored := 0, 0
	for rows.Next() {
		var q model.InterviewQuestion
		var review []byte
		if err = rows.Scan(&q.ID, &q.Position, &q.Text, &q.Answer, &q.Feedback, &q.Score, &q.AnsweredAt, &review, &q.PlanTaskID); err != nil {
			return p, err
		}
		if review != nil {
			if err = json.Unmarshal(review, &q.Review); err != nil {
				return p, err
			}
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
	err = tx.QueryRowContext(ctx, query.LockInterview, id, u.ID).Scan(&status, &mode)
	if err != nil {
		return model.InterviewSession{}, normalizeError(err)
	}
	var question string
	var oldAnswer *string
	err = tx.QueryRowContext(ctx, query.GetInterviewAnswer, qid, id).Scan(&question, &oldAnswer)
	if err != nil {
		return model.InterviewSession{}, normalizeError(err)
	}
	if oldAnswer != nil {
		if *oldAnswer != answer {
			return model.InterviewSession{}, repository.ErrConflict
		}
		if err = tx.Commit(); err != nil {
			return model.InterviewSession{}, err
		}
		return s.Interview(ctx, u, id)
	}
	if status != "active" {
		return model.InterviewSession{}, repository.ErrConflict
	}
	var next int64
	if err = tx.QueryRowContext(ctx, query.NextInterviewQuestion, id).Scan(&next); err != nil {
		return model.InterviewSession{}, normalizeError(err)
	}
	if next != qid {
		return model.InterviewSession{}, repository.ErrConflict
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
	var review []byte
	var reviewKey *string
	if evaluation.Review != nil {
		review, err = json.Marshal(evaluation.Review)
		if err != nil {
			return model.InterviewSession{}, err
		}
		if topic := strings.TrimSpace(evaluation.Review.Topic); topic != "" {
			key := reviewTaskKey(topic)
			reviewKey = &key
		}
	}
	_, err = tx.ExecContext(ctx, query.SaveInterviewAnswer, qid, answer, evaluation.Feedback, evaluation.Score, review, reviewKey)
	if err != nil {
		return model.InterviewSession{}, err
	}
	_, err = tx.ExecContext(ctx, query.CompleteInterview, id)
	if err != nil {
		return model.InterviewSession{}, err
	}
	if err = tx.Commit(); err != nil {
		return model.InterviewSession{}, err
	}
	return s.Interview(ctx, u, id)
}

func (s Store) SaveInterviewReviewTask(ctx context.Context, u model.User, sessionID, questionID int64) (int64, error) {
	var topic string
	if err := s.DB.QueryRowContext(ctx, query.GetInterviewReviewTopic, sessionID, u.ID, questionID).Scan(&topic); err != nil {
		return 0, normalizeError(err)
	}
	return s.saveReviewTask(ctx, u, topic)
}
