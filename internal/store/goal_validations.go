package store

import (
	"context"
	"database/sql"
	"errors"
)

const goalValidationsSchema = `
CREATE TABLE IF NOT EXISTS goal_validations (
	input_hash TEXT PRIMARY KEY,
	goal_type TEXT NOT NULL,
	goal_text TEXT NOT NULL,
	model TEXT NOT NULL,
	result_json TEXT NOT NULL,
	created_at TEXT NOT NULL DEFAULT (datetime('now'))
)`

// GoalValidation is a stored decisions-backed goal check (doubles as a cache).
type GoalValidation struct {
	InputHash  string
	GoalType   string
	GoalText   string
	Model      string
	ResultJSON string
}

// LoadGoalValidation returns the cached check for hash, or ok=false.
func (s *Store) LoadGoalValidation(ctx context.Context, hash string) (GoalValidation, bool, error) {
	var g GoalValidation
	err := s.db.QueryRowContext(ctx, `
		SELECT input_hash, goal_type, goal_text, model, result_json
		FROM goal_validations WHERE input_hash = ?`, hash,
	).Scan(&g.InputHash, &g.GoalType, &g.GoalText, &g.Model, &g.ResultJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return GoalValidation{}, false, nil
	}
	if err != nil {
		return GoalValidation{}, false, err
	}
	return g, true, nil
}

// SaveGoalValidation upserts a goal check result.
func (s *Store) SaveGoalValidation(ctx context.Context, g GoalValidation) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO goal_validations (input_hash, goal_type, goal_text, model, result_json)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(input_hash) DO UPDATE SET
			model = excluded.model,
			result_json = excluded.result_json,
			created_at = datetime('now')`,
		g.InputHash, g.GoalType, g.GoalText, g.Model, g.ResultJSON,
	)
	return err
}
