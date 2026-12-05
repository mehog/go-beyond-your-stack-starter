package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/mehog/go-beyond-your-stack/internal/learning"
)

func (s *Store) UpsertGraphAddition(ctx context.Context, profileID, graphID int64, target learning.Level) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var rowID int64
	err = tx.QueryRowContext(ctx, `
		SELECT id FROM user_additions
		WHERE profile_id = ? AND graph_skill_id = ? AND custom_skill_id IS NULL`,
		profileID, graphID,
	).Scan(&rowID)
	switch {
	case err == nil:
		_, err = tx.ExecContext(ctx, `UPDATE user_additions SET target_level = ? WHERE id = ?`, int(target), rowID)
	case errors.Is(err, sql.ErrNoRows):
		_, err = tx.ExecContext(ctx, `
			INSERT INTO user_additions (profile_id, graph_skill_id, target_level) VALUES (?, ?, ?)`,
			profileID, graphID, int(target),
		)
	default:
		return err
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) UpsertCustomAddition(ctx context.Context, profileID, customID int64, target learning.Level) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var rowID int64
	err = tx.QueryRowContext(ctx, `
		SELECT id FROM user_additions
		WHERE profile_id = ? AND custom_skill_id = ? AND graph_skill_id IS NULL`,
		profileID, customID,
	).Scan(&rowID)
	switch {
	case err == nil:
		_, err = tx.ExecContext(ctx, `UPDATE user_additions SET target_level = ? WHERE id = ?`, int(target), rowID)
	case errors.Is(err, sql.ErrNoRows):
		_, err = tx.ExecContext(ctx, `
			INSERT INTO user_additions (profile_id, custom_skill_id, target_level) VALUES (?, ?, ?)`,
			profileID, customID, int(target),
		)
	default:
		return err
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}
