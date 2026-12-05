package store

import (
	"context"

	"github.com/mehog/go-beyond-your-stack/internal/learning"
)

func (s *Store) WaiveSkillKey(ctx context.Context, profileID int64, key learning.SkillKey) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if key.GraphID != 0 {
		_, err = tx.ExecContext(ctx, `
			INSERT OR IGNORE INTO waivers (profile_id, graph_skill_id) VALUES (?, ?)`,
			profileID, key.GraphID,
		)
	} else {
		_, err = tx.ExecContext(ctx, `
			INSERT OR IGNORE INTO waivers (profile_id, custom_skill_id) VALUES (?, ?)`,
			profileID, key.CustomID,
		)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) UnwaiveSkillKey(ctx context.Context, profileID int64, key learning.SkillKey) error {
	if key.GraphID != 0 {
		_, err := s.db.ExecContext(ctx, `
			DELETE FROM waivers WHERE profile_id = ? AND graph_skill_id = ?`,
			profileID, key.GraphID,
		)
		return err
	}
	_, err := s.db.ExecContext(ctx, `
		DELETE FROM waivers WHERE profile_id = ? AND custom_skill_id = ?`,
		profileID, key.CustomID,
	)
	return err
}
