package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"skillsprint_back/internal/model"
	"skillsprint_back/internal/repository/postgres/query"
)

func (s Store) Progress(ctx context.Context, u model.User, from, to time.Time) (model.Progress, error) {
	p := model.Progress{
		From:     from.Format("2006-01-02"),
		To:       to.Format("2006-01-02"),
		Timezone: u.Timezone,
		Days:     []model.DailyActivity{},
		Topics:   []model.TopicProgress{},
	}
	err := s.DB.QueryRowContext(ctx, query.ProgressSummary, u.ID).Scan(&p.Summary.TotalAttempts, &p.Summary.CorrectAttempts, &p.Summary.QuestionsCompleted)
	if err != nil {
		return p, err
	}
	p.Summary.AccuracyPercent = model.Percent(p.Summary.CorrectAttempts, p.Summary.TotalAttempts)
	if err = s.DB.QueryRowContext(ctx, query.StudySeconds, u.ID).Scan(&p.Summary.StudySeconds); err != nil {
		return p, err
	}
	rows, err := s.DB.QueryContext(ctx, query.ActivityEvents+query.DailyActivity, u.ID, u.Timezone, p.From, p.To)
	if err != nil {
		return p, err
	}
	dates := map[string]model.DailyActivity{}
	for rows.Next() {
		var d model.DailyActivity
		if err = rows.Scan(&d.Date, &d.Attempts, &d.CorrectAttempts, &d.StudySeconds); err != nil {
			rows.Close()
			return p, err
		}
		d.Active = true
		dates[d.Date] = d
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return p, err
	}
	for day := from; !day.After(to); day = day.AddDate(0, 0, 1) {
		key := day.Format("2006-01-02")
		d, ok := dates[key]
		if !ok {
			d.Date = key
		}
		p.Days = append(p.Days, d)
	}
	rows, err = s.DB.QueryContext(ctx, query.ActivityEvents+query.ActiveDates, u.ID, u.Timezone)
	if err != nil {
		return p, err
	}
	active := map[string]bool{}
	for rows.Next() {
		var key string
		if err = rows.Scan(&key); err != nil {
			rows.Close()
			return p, err
		}
		active[key] = true
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return p, err
	}
	today := time.Now().In(model.Location(u))
	if !active[today.Format("2006-01-02")] {
		today = today.AddDate(0, 0, -1)
	}
	for active[today.Format("2006-01-02")] {
		p.Summary.StreakDays++
		today = today.AddDate(0, 0, -1)
	}
	rows, err = s.DB.QueryContext(ctx, query.TopicProgress, u.ID)
	if err != nil {
		return p, err
	}
	for rows.Next() {
		var t model.TopicProgress
		if err = rows.Scan(&t.Topic, &t.Attempts, &t.CorrectAttempts); err != nil {
			rows.Close()
			return p, err
		}
		t.AccuracyPercent = model.Percent(t.CorrectAttempts, t.Attempts)
		p.Topics = append(p.Topics, t)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return p, err
	}
	plan, err := s.Plan(ctx, u)
	if err != nil {
		return p, err
	}
	var weakest float64 = 101
	scores := map[string]float64{}
	for _, t := range p.Topics {
		scores[t.Topic] = t.AccuracyPercent
	}
	for _, task := range plan.Tasks {
		if !task.Completed && scores[task.Topic] < weakest {
			t := task
			p.NextFocus = &t
			weakest = scores[t.Topic]
		}
	}
	var lastID int64
	err = s.DB.QueryRowContext(ctx, query.LastPracticeID, u.ID).Scan(&lastID)
	if err == nil {
		last, e := s.Practice(ctx, u, lastID)
		if e != nil {
			return p, e
		}
		p.LastPractice = &last
	} else if !errors.Is(err, sql.ErrNoRows) {
		return p, err
	}
	return p, nil
}
