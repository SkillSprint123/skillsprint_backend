package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"skillsprint_back/internal/model"
)

type taskTemplate struct {
	topic, title, kind string
	minutes            int
}

func templates(role string) []taskTemplate {
	frontend := []taskTemplate{
		{"JavaScript", "Повторить замыкания", "theory", 15}, {"JavaScript", "Разобраться с Event Loop", "practice", 20},
		{"React", "Повторить useEffect", "theory", 15}, {"React", "Ответить на вопросы по React", "practice", 10},
		{"TypeScript", "Повторить сужение типов и generics", "theory", 20}, {"TypeScript", "Разобрать типизацию HTTP-ответов", "practice", 20},
		{"Архитектура", "Изучить границы модулей и обмен данными", "theory", 20}, {"Архитектура", "Спроектировать API небольшого приложения", "practice", 25},
	}
	backend := []taskTemplate{
		{"Go", "Повторить интерфейсы и обработку ошибок", "theory", 15}, {"Go", "Разобрать goroutine и context", "practice", 20},
		{"SQL", "Повторить JOIN и индексы", "theory", 20}, {"SQL", "Написать запрос агрегации статистики", "practice", 20},
		{"HTTP", "Повторить методы HTTP и коды ответа", "theory", 15}, {"HTTP", "Спроектировать обработку повторных запросов", "practice", 20},
		{"Архитектура", "Изучить границы модулей и обмен данными", "theory", 20}, {"Архитектура", "Спроектировать API небольшого приложения", "practice", 25},
	}
	if role == "backend" {
		return backend
	}
	if role == "fullstack" {
		return append(frontend, backend[:6]...)
	}
	return frontend
}
func (s Store) Goal(ctx context.Context, u model.User) (*model.Goal, error) {
	var g model.Goal
	err := s.DB.QueryRowContext(ctx, `SELECT role,current_level,target_level,to_char(interview_date,'YYYY-MM-DD'),daily_minutes,updated_at FROM goals WHERE user_id=$1`, u.ID).Scan(&g.Role, &g.CurrentLevel, &g.TargetLevel, &g.InterviewDate, &g.DailyMinutes, &g.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	// Calendar days, independent of DST and the server's time zone.
	target, _ := time.Parse("2006-01-02", g.InterviewDate)
	today, _ := time.Parse("2006-01-02", time.Now().In(Location(u)).Format("2006-01-02"))
	g.DaysUntilInterview = int(target.Sub(today).Hours() / 24)
	return &g, nil
}
func (s Store) SaveGoal(ctx context.Context, u model.User, g model.GoalInput) (*model.Goal, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	// Serialize edits for this user, including creation of their first goal.
	if _, err = tx.ExecContext(ctx, `SELECT id FROM users WHERE id=$1 FOR UPDATE`, u.ID); err != nil {
		return nil, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO goals(user_id,role,current_level,target_level,interview_date,daily_minutes) VALUES($1,$2,$3,$4,$5,$6)
 ON CONFLICT(user_id) DO UPDATE SET role=EXCLUDED.role,current_level=EXCLUDED.current_level,target_level=EXCLUDED.target_level,interview_date=EXCLUDED.interview_date,daily_minutes=EXCLUDED.daily_minutes,updated_at=NOW()`, u.ID, g.Role, g.CurrentLevel, g.TargetLevel, g.InterviewDate, g.DailyMinutes)
	if err != nil {
		return nil, err
	}
	// A change of role replaces the curriculum; other goal edits preserve all checkmarks.
	if _, err = tx.ExecContext(ctx, `DELETE FROM plan_tasks WHERE user_id=$1 AND task_key NOT LIKE $2`, u.ID, g.Role+"/%"); err != nil {
		return nil, err
	}
	day := time.Now().In(Location(u))
	used := 0
	for i, t := range templates(g.Role) {
		if used > 0 && used+t.minutes > g.DailyMinutes {
			day = day.AddDate(0, 0, 1)
			used = 0
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO plan_tasks(user_id,task_key,topic,title,kind,estimated_minutes,scheduled_date) VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT(user_id,task_key) DO NOTHING`, u.ID, fmt.Sprintf("%s/%d", g.Role, i), t.topic, t.title, t.kind, t.minutes, day.Format("2006-01-02"))
		if err != nil {
			return nil, err
		}
		used += t.minutes
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return s.Goal(ctx, u)
}
func (s Store) Plan(ctx context.Context, u model.User) (model.Plan, error) {
	p := model.Plan{Topics: []model.PlanTopic{}, Tasks: []model.PlanTask{}, Today: []model.PlanTask{}}
	var err error
	p.Goal, err = s.Goal(ctx, u)
	if err != nil {
		return p, err
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT id,topic,title,kind,estimated_minutes,to_char(scheduled_date,'YYYY-MM-DD'),completed,completed_at FROM plan_tasks WHERE user_id=$1 ORDER BY scheduled_date,id`, u.ID)
	if err != nil {
		return p, err
	}
	defer rows.Close()
	indexes := map[string]int{}
	today := time.Now().In(Location(u)).Format("2006-01-02")
	for rows.Next() {
		var t model.PlanTask
		if err = rows.Scan(&t.ID, &t.Topic, &t.Title, &t.Kind, &t.EstimatedMinutes, &t.ScheduledDate, &t.Completed, &t.CompletedAt); err != nil {
			return p, err
		}
		p.Tasks = append(p.Tasks, t)
		p.TotalTasks++
		if t.Completed {
			p.CompletedTasks++
		}
		// Include unfinished overdue tasks so they do not silently disappear tomorrow.
		if t.ScheduledDate == today || (t.ScheduledDate < today && !t.Completed) {
			p.Today = append(p.Today, t)
		}
		idx, ok := indexes[t.Topic]
		if !ok {
			idx = len(p.Topics)
			indexes[t.Topic] = idx
			p.Topics = append(p.Topics, model.PlanTopic{Topic: t.Topic})
		}
		p.Topics[idx].TotalTasks++
		if t.Completed {
			p.Topics[idx].CompletedTasks++
		}
	}
	if err = rows.Err(); err != nil {
		return p, err
	}
	p.ProgressPercent = Percent(p.CompletedTasks, p.TotalTasks)
	for i := range p.Topics {
		p.Topics[i].ProgressPercent = Percent(p.Topics[i].CompletedTasks, p.Topics[i].TotalTasks)
	}
	return p, nil
}
func (s Store) SetTaskCompleted(ctx context.Context, u model.User, id int64, completed bool) (model.PlanTask, error) {
	var t model.PlanTask
	err := s.DB.QueryRowContext(ctx, `UPDATE plan_tasks SET completed=$3,completed_at=CASE WHEN $3 THEN COALESCE(completed_at,NOW()) ELSE NULL END WHERE id=$1 AND user_id=$2 RETURNING id,topic,title,kind,estimated_minutes,to_char(scheduled_date,'YYYY-MM-DD'),completed,completed_at`, id, u.ID, completed).Scan(&t.ID, &t.Topic, &t.Title, &t.Kind, &t.EstimatedMinutes, &t.ScheduledDate, &t.Completed, &t.CompletedAt)
	return t, normalizeError(err)
}
