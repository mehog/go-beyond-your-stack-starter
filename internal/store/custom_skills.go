package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/mehog/go-beyond-your-stack/internal/learning"
)

func (s *Store) EnsureCustomSkill(ctx context.Context, profileID int64, displayName string) (int64, error) {
	displayName = strings.TrimSpace(displayName)
	if displayName == "" {
		return 0, errors.New("custom skill name required")
	}
	norm := learning.NormalizeSkillName(displayName)
	var id int64
	err := s.db.QueryRowContext(ctx, `
		SELECT id FROM custom_skills WHERE profile_id = ? AND normalized_name = ?`,
		profileID, norm,
	).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO custom_skills (profile_id, display_name, normalized_name) VALUES (?, ?, ?)`,
		profileID, displayName, norm,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) AddCustomRequirement(ctx context.Context, profileID, customID int64, target learning.Level) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO user_additions (profile_id, custom_skill_id, target_level) VALUES (?, ?, ?)`,
		profileID, customID, int(target),
	); err != nil {
		return err
	}
	return tx.Commit()
}
