package repository

import (
	"context"
	"database/sql"
	"errors"
	"skillsprint_back/internal/model"
)

func (s Store) StartStudy(ctx context.Context, u model.User, kind string) (model.StudySession, error) {
	var p model.StudySession
	err := s.DB.QueryRowContext(ctx, `INSERT INTO study_sessions(user_id,kind) VALUES($1,$2) RETURNING id,kind,started_at,active_seconds,completed_at`, u.ID, kind).Scan(&p.ID, &p.Kind, &p.StartedAt, &p.ActiveSeconds, &p.CompletedAt)
	return p, err
}
func (s Store) ReportStudy(ctx context.Context, u model.User, id int64, sequence, seconds int, completed bool) (model.StudySession, error) {
	var p model.StudySession
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return p, err
	}
	defer tx.Rollback()
	err = tx.QueryRowContext(ctx, `SELECT id,kind,started_at,active_seconds,completed_at FROM study_sessions WHERE id=$1 AND user_id=$2 FOR UPDATE`, id, u.ID).Scan(&p.ID, &p.Kind, &p.StartedAt, &p.ActiveSeconds, &p.CompletedAt)
	if err != nil {
		return p, normalizeError(err)
	}
	if err = tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(sequence),0) FROM study_session_reports WHERE session_id=$1`, id).Scan(&p.LastSequence); err != nil {
		return p, err
	}
	var oldSeconds int
	var oldCompleted bool
	err = tx.QueryRowContext(ctx, `SELECT active_seconds,completed FROM study_session_reports WHERE session_id=$1 AND sequence=$2`, id, sequence).Scan(&oldSeconds, &oldCompleted)
	if err == nil {
		if oldSeconds != seconds || oldCompleted != completed {
			return p, ErrConflict
		}
		return p, tx.Commit()
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return p, err
	}
	if p.CompletedAt != nil || sequence != p.LastSequence+1 {
		return p, ErrConflict
	}
	// Also disallow overlapping timers from counting the same seconds twice.
	if _, err = tx.ExecContext(ctx, `SELECT id FROM users WHERE id=$1 FOR UPDATE`, u.ID); err != nil {
		return p, err
	}
	var allowed bool
	if err = tx.QueryRowContext(ctx, `SELECT $2 <= GREATEST(0,FLOOR(EXTRACT(EPOCH FROM (clock_timestamp()-last_reported_at))))+2 AND active_seconds+$2 <= GREATEST(0,FLOOR(EXTRACT(EPOCH FROM (clock_timestamp()-started_at))))+2 FROM study_sessions WHERE id=$1`, id, seconds).Scan(&allowed); err != nil {
		return p, err
	}
	if !allowed {
		return p, ErrInvalid
	}
	var overlaps bool
	if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM study_session_reports r JOIN study_sessions s ON s.id=r.session_id WHERE s.user_id=$1 AND r.active_seconds>0 AND r.reported_at>clock_timestamp()-make_interval(secs=>$2) AND r.session_id<>$3)`, u.ID, seconds, id).Scan(&overlaps); err != nil {
		return p, err
	}
	if seconds > 0 && overlaps {
		return p, ErrConflict
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO study_session_reports(session_id,sequence,active_seconds,completed) VALUES($1,$2,$3,$4)`, id, sequence, seconds, completed); err != nil {
		return p, err
	}
	err = tx.QueryRowContext(ctx, `UPDATE study_sessions SET active_seconds=active_seconds+$2,last_reported_at=clock_timestamp(),completed_at=CASE WHEN $3 THEN clock_timestamp() ELSE NULL END WHERE id=$1 RETURNING active_seconds,completed_at`, id, seconds, completed).Scan(&p.ActiveSeconds, &p.CompletedAt)
	if err != nil {
		return p, err
	}
	p.LastSequence = sequence
	return p, tx.Commit()
}
