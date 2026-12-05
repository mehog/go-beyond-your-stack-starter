package store

import (
	"context"
	"strings"
)

const planEventCap = 50

func (s *Store) AppendPlanEvents(ctx context.Context, profileID int64, messages []string) error {
	clean := make([]string, 0, len(messages))
	for _, m := range messages {
		m = strings.TrimSpace(m)
		if m != "" {
			clean = append(clean, m)
		}
	}
	if len(clean) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for _, msg := range clean {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO plan_change_events (profile_id, message) VALUES (?, ?)`,
			profileID, msg,
		); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM plan_change_events WHERE profile_id = ? AND id NOT IN (
			SELECT id FROM plan_change_events WHERE profile_id = ? ORDER BY id DESC LIMIT ?
		)`, profileID, profileID, planEventCap); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) LoadPlanEvents(ctx context.Context, profileID int64, limit int) ([]string, error) {
	if limit <= 0 {
		limit = planEventCap
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT message FROM plan_change_events
		WHERE profile_id = ?
		ORDER BY id DESC
		LIMIT ?`, profileID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var msg string
		if err := rows.Scan(&msg); err != nil {
			return nil, err
		}
		out = append(out, msg)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Newest first in DB; UI expects chronological with newest near top (prototype prepends).
	return out, nil
}
