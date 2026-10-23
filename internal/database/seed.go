package database

import (
	"context"
	"database/sql"
	"fmt"
)

// SeedDemo only adds missing sample questions/options. It never clears a table.
func SeedDemo(ctx context.Context, db *sql.DB) error {
	samples := demoQuestions()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, lockDemoSeed); err != nil {
		return err
	}
	for _, q := range samples {
		var id int64
		err = tx.QueryRowContext(ctx, findDemoQuestion, q.topic, q.text).Scan(&id)
		if err == sql.ErrNoRows {
			err = tx.QueryRowContext(ctx, insertDemoQuestion, q.text, q.topic).Scan(&id)
		}
		if err != nil {
			return fmt.Errorf("seed question: %w", err)
		}
		options := []string{q.wrong[0], q.correct, q.wrong[1], q.wrong[2]}
		for i, text := range options {
			if _, err = tx.ExecContext(ctx, insertDemoOption, id, text, i == 1, i+1); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}
