package postgres

import (
	"context"
	"strings"
	"time"

	"skillsprint_back/internal/model"
	"skillsprint_back/internal/repository/postgres/query"
)

func (s Store) Plan(ctx context.Context, u model.User) (model.Plan, error) {
	p := model.Plan{Topics: []model.PlanTopic{}, Tasks: []model.PlanTask{}, Today: []model.PlanTask{}}
	var err error
	p.Goal, err = s.Goal(ctx, u)
	if err != nil {
		return p, err
	}
	rows, err := s.DB.QueryContext(ctx, query.ListPlanTasks, u.ID)
	if err != nil {
		return p, err
	}
	defer rows.Close()
	indexes := map[string]int{}
	today := time.Now().In(model.Location(u)).Format("2006-01-02")
	for rows.Next() {
		var t model.PlanTask
		if err = rows.Scan(&t.ID, &t.Topic, &t.Title, &t.Kind, &t.EstimatedMinutes, &t.ScheduledDate, &t.Completed, &t.CompletedAt, &t.FromReview); err != nil {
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
	p.ProgressPercent = model.Percent(p.CompletedTasks, p.TotalTasks)
	for i := range p.Topics {
		p.Topics[i].ProgressPercent = model.Percent(p.Topics[i].CompletedTasks, p.Topics[i].TotalTasks)
	}
	return p, nil
}

func (s Store) SetTaskCompleted(ctx context.Context, u model.User, id int64, completed bool) (model.PlanTask, error) {
	var t model.PlanTask
	err := s.DB.QueryRowContext(ctx, query.SetTaskCompleted, id, u.ID, completed).Scan(
		&t.ID, &t.Topic, &t.Title, &t.Kind, &t.EstimatedMinutes,
		&t.ScheduledDate, &t.Completed, &t.CompletedAt, &t.FromReview,
	)
	return t, normalizeError(err)
}

func reviewTaskKey(topic string) string {
	// Preserve the namespace of existing interview tasks so both reviews deduplicate against them.
	return query.ReviewTaskPrefix + strings.ToLower(strings.Join(strings.Fields(topic), " "))
}

func (s Store) saveReviewTask(ctx context.Context, u model.User, topic string) (int64, error) {
	var taskID int64
	today := time.Now().In(model.Location(u)).Format("2006-01-02")
	err := s.DB.QueryRowContext(ctx, query.SaveReviewTask, u.ID, reviewTaskKey(topic), topic, today).Scan(&taskID)
	return taskID, normalizeError(err)
}
