package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"skillsprint_back/internal/model"
	"skillsprint_back/internal/plan"
	"skillsprint_back/internal/repository/postgres/query"
)

func (s Store) Goal(ctx context.Context, u model.User) (*model.Goal, error) {
	var g model.Goal
	err := s.DB.QueryRowContext(ctx, query.GetGoal, u.ID).Scan(&g.Role, &g.CurrentLevel, &g.TargetLevel, &g.InterviewDate, &g.DailyMinutes, &g.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	// Calendar days, independent of DST and the server's time zone.
	target, _ := time.Parse("2006-01-02", g.InterviewDate)
	today, _ := time.Parse("2006-01-02", time.Now().In(model.Location(u)).Format("2006-01-02"))
	g.DaysUntilInterview = int(target.Sub(today).Hours() / 24)
	return &g, nil
}

func (s Store) SaveGoal(ctx context.Context, u model.User, g model.GoalSettings) (*model.Goal, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	// Serialize edits for this user, including creation of their first goal.
	if _, err = tx.ExecContext(ctx, query.LockUser, u.ID); err != nil {
		return nil, err
	}
	_, err = tx.ExecContext(ctx, query.UpsertGoal, u.ID, g.Role, g.CurrentLevel, g.TargetLevel, g.InterviewDate, g.DailyMinutes)
	if err != nil {
		return nil, err
	}
	// A change of role replaces the curriculum; other goal edits preserve all checkmarks.
	if _, err = tx.ExecContext(ctx, query.DeleteOtherRoleTasks, u.ID, g.Role+"/%"); err != nil {
		return nil, err
	}
	day := time.Now().In(model.Location(u))
	used := 0
	for i, t := range plan.Templates(g.Role) {
		if used > 0 && used+t.Minutes > g.DailyMinutes {
			day = day.AddDate(0, 0, 1)
			used = 0
		}
		_, err = tx.ExecContext(ctx, query.InsertPlanTask, u.ID, fmt.Sprintf("%s/%d", g.Role, i), t.Topic, t.Title, t.Kind, t.Minutes, day.Format("2006-01-02"))
		if err != nil {
			return nil, err
		}
		used += t.Minutes
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return s.Goal(ctx, u)
}
