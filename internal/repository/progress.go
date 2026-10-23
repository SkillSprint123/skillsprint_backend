package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"skillsprint_back/internal/model"
)

const activityEvents = `WITH events AS (
 SELECT answered_at AS at,1 AS attempts,CASE WHEN is_correct THEN 1 ELSE 0 END AS correct,0 AS seconds FROM answer_attempts WHERE user_id=$1
 UNION ALL SELECT r.reported_at,0,0,r.active_seconds FROM study_session_reports r JOIN study_sessions s ON s.id=r.session_id WHERE s.user_id=$1 AND r.active_seconds>0
 UNION ALL SELECT completed_at,0,0,0 FROM plan_tasks WHERE user_id=$1 AND completed_at IS NOT NULL
 UNION ALL SELECT q.answered_at,0,0,0 FROM interview_questions q JOIN interview_sessions s ON s.id=q.session_id WHERE s.user_id=$1 AND q.answered_at IS NOT NULL
) `

func (s Store) Progress(ctx context.Context, u model.User, from, to time.Time) (model.Progress, error) {
	p := model.Progress{From: from.Format("2006-01-02"), To: to.Format("2006-01-02"), Timezone: u.Timezone, Days: []model.DailyActivity{}, Topics: []model.TopicProgress{}}
	err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*),COUNT(*) FILTER(WHERE is_correct),COUNT(DISTINCT question_id) FROM answer_attempts WHERE user_id=$1`, u.ID).Scan(&p.Summary.TotalAttempts, &p.Summary.CorrectAttempts, &p.Summary.QuestionsCompleted)
	if err != nil {
		return p, err
	}
	p.Summary.AccuracyPercent = Percent(p.Summary.CorrectAttempts, p.Summary.TotalAttempts)
	if err = s.DB.QueryRowContext(ctx, `SELECT COALESCE(SUM(active_seconds),0) FROM study_sessions WHERE user_id=$1`, u.ID).Scan(&p.Summary.StudySeconds); err != nil {
		return p, err
	}
	rows, err := s.DB.QueryContext(ctx, activityEvents+`SELECT to_char((at AT TIME ZONE $2)::date,'YYYY-MM-DD'),SUM(attempts),SUM(correct),SUM(seconds) FROM events WHERE (at AT TIME ZONE $2)::date BETWEEN $3::date AND $4::date GROUP BY 1 ORDER BY 1`, u.ID, u.Timezone, p.From, p.To)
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
	rows, err = s.DB.QueryContext(ctx, activityEvents+`SELECT DISTINCT to_char((at AT TIME ZONE $2)::date,'YYYY-MM-DD') FROM events`, u.ID, u.Timezone)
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
	today := time.Now().In(Location(u))
	if !active[today.Format("2006-01-02")] {
		today = today.AddDate(0, 0, -1)
	}
	for active[today.Format("2006-01-02")] {
		p.Summary.StreakDays++
		today = today.AddDate(0, 0, -1)
	}
	rows, err = s.DB.QueryContext(ctx, `SELECT topic,COUNT(a.id),COUNT(a.id) FILTER(WHERE a.is_correct) FROM (
 SELECT topic FROM plan_tasks WHERE user_id=$1 UNION SELECT q.topic FROM questions q JOIN answer_attempts a ON a.question_id=q.id WHERE a.user_id=$1
 ) topics LEFT JOIN questions q USING(topic) LEFT JOIN answer_attempts a ON a.question_id=q.id AND a.user_id=$1 GROUP BY topic ORDER BY topic`, u.ID)
	if err != nil {
		return p, err
	}
	for rows.Next() {
		var t model.TopicProgress
		if err = rows.Scan(&t.Topic, &t.Attempts, &t.CorrectAttempts); err != nil {
			rows.Close()
			return p, err
		}
		t.AccuracyPercent = Percent(t.CorrectAttempts, t.Attempts)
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
	err = s.DB.QueryRowContext(ctx, `SELECT id FROM practice_sessions WHERE user_id=$1 ORDER BY started_at DESC,id DESC LIMIT 1`, u.ID).Scan(&lastID)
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
