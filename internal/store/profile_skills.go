package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/mehog/go-beyond-your-stack/internal/learning"
)

// UpsertProfileGraphSkill inserts or updates a graph skill on the profile.
func (s *Store) UpsertProfileGraphSkill(
	ctx context.Context,
	profileID, graphID int64,
	level learning.Level,
	years float64,
) error {
	if graphID == 0 {
		return errors.New("graphSkillId required")
	}
	if level < learning.LevelNone || level > learning.LevelStrong {
		return fmt.Errorf("invalid level")
	}
	if years < 0 || years > 60 {
		return fmt.Errorf("years must be between 0 and 60")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var rowID int64
	err = tx.QueryRowContext(ctx, `
		SELECT id FROM profile_skills
		WHERE profile_id = ? AND graph_skill_id = ? AND custom_skill_id IS NULL`,
		profileID, graphID,
	).Scan(&rowID)
	switch {
	case err == nil:
		_, err = tx.ExecContext(ctx, `
			UPDATE profile_skills SET level = ?, years = ? WHERE id = ?`,
			int(level), years, rowID,
		)
	case errors.Is(err, sql.ErrNoRows):
		_, err = tx.ExecContext(ctx, `
			INSERT INTO profile_skills (profile_id, graph_skill_id, level, years)
			VALUES (?, ?, ?, ?)`,
			profileID, graphID, int(level), years,
		)
	default:
		return err
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

// DeleteProfileGraphSkill removes a graph skill from the profile.
func (s *Store) DeleteProfileGraphSkill(ctx context.Context, profileID, graphID int64) error {
	if graphID == 0 {
		return errors.New("graphSkillId required")
	}
	_, err := s.db.ExecContext(ctx, `
		DELETE FROM profile_skills
		WHERE profile_id = ? AND graph_skill_id = ? AND custom_skill_id IS NULL`,
		profileID, graphID,
	)
	return err
}
