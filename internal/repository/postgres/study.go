package postgres

import (
	"context"
	"database/sql"
	"errors"

	"skillsprint_back/internal/model"
	"skillsprint_back/internal/repository"
	"skillsprint_back/internal/repository/postgres/query"
)

func (s Store) StartStudy(ctx context.Context, u model.User, kind string) (model.StudySession, error) {
	var p model.StudySession
	err := s.DB.QueryRowContext(ctx, query.CreateStudy, u.ID, kind).Scan(&p.ID, &p.Kind, &p.StartedAt, &p.ActiveSeconds, &p.CompletedAt)
	return p, err
}

func (s Store) ReportStudy(ctx context.Context, u model.User, id int64, sequence, seconds int, completed bool) (model.StudySession, error) {
	var p model.StudySession
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return p, err
	}
	defer tx.Rollback()
	err = tx.QueryRowContext(ctx, query.LockStudy, id, u.ID).Scan(&p.ID, &p.Kind, &p.StartedAt, &p.ActiveSeconds, &p.CompletedAt)
	if err != nil {
		return p, normalizeError(err)
	}
	if err = tx.QueryRowContext(ctx, query.LastStudySequence, id).Scan(&p.LastSequence); err != nil {
		return p, err
	}
	var oldSeconds int
	var oldCompleted bool
	err = tx.QueryRowContext(ctx, query.GetStudyReport, id, sequence).Scan(&oldSeconds, &oldCompleted)
	if err == nil {
		if oldSeconds != seconds || oldCompleted != completed {
			return p, repository.ErrConflict
		}
		return p, tx.Commit()
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return p, err
	}
	if p.CompletedAt != nil || sequence != p.LastSequence+1 {
		return p, repository.ErrConflict
	}
	// Also disallow overlapping timers from counting the same seconds twice.
	if _, err = tx.ExecContext(ctx, query.LockStudyUser, u.ID); err != nil {
		return p, err
	}
	var allowed bool
	if err = tx.QueryRowContext(ctx, query.StudyElapsedAllowed, id, seconds).Scan(&allowed); err != nil {
		return p, err
	}
	if !allowed {
		return p, repository.ErrInvalid
	}
	var overlaps bool
	if err = tx.QueryRowContext(ctx, query.StudyOverlaps, u.ID, seconds, id).Scan(&overlaps); err != nil {
		return p, err
	}
	if seconds > 0 && overlaps {
		return p, repository.ErrConflict
	}
	if _, err = tx.ExecContext(ctx, query.InsertStudyReport, id, sequence, seconds, completed); err != nil {
		return p, err
	}
	err = tx.QueryRowContext(ctx, query.UpdateStudy, id, seconds, completed).Scan(&p.ActiveSeconds, &p.CompletedAt)
	if err != nil {
		return p, err
	}
	p.LastSequence = sequence
	return p, tx.Commit()
}
