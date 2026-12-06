package store

import (
	"context"
	"database/sql"

	"github.com/mehog/go-beyond-your-stack/internal/learning"
)

// AIGraphSkill is a goal skill with target level from an AI draft.
type AIGraphSkill struct {
	Name        string
	TargetLevel learning.Level
}

// AIGraphEdge is a hard prerequisite between custom skills by display name.
type AIGraphEdge struct {
	Before string
	After  string
}

// AIGraphClaim is a user-stated skill level stored without verification.
type AIGraphClaim struct {
	Name  string
	Level learning.Level
	Years float64
}

// LoadSkillPrerequisites returns hard edges for a profile's AI graph (custom skill ids).
func (s *Store) LoadSkillPrerequisites(ctx context.Context, profileID int64) ([]learning.Edge, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT before_custom_id, after_custom_id FROM skill_prerequisites WHERE profile_id = ?`,
		profileID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []learning.Edge
	for rows.Next() {
		var before, after int64
		if err := rows.Scan(&before, &after); err != nil {
			return nil, err
		}
		out = append(out, learning.Edge{Before: before, After: after})
	}
	return out, rows.Err()
}

// CommitAIGraph persists an AI-generated graph, prerequisites, and user claims for one profile.
func (s *Store) CommitAIGraph(
	ctx context.Context,
	profileID int64,
	skills []AIGraphSkill,
	edges []AIGraphEdge,
	claims []AIGraphClaim,
) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	nameToID := make(map[string]int64)
	ensure := func(displayName string) (int64, error) {
		norm := learning.NormalizeSkillName(displayName)
		if id, ok := nameToID[norm]; ok {
			return id, nil
		}
		var id int64
		err := tx.QueryRowContext(ctx, `
			SELECT id FROM custom_skills WHERE profile_id = ? AND normalized_name = ?`,
			profileID, norm,
		).Scan(&id)
		if err == nil {
			nameToID[norm] = id
			return id, nil
		}
		if err != sql.ErrNoRows {
			return 0, err
		}
		res, err := tx.ExecContext(ctx, `
			INSERT INTO custom_skills (profile_id, display_name, normalized_name) VALUES (?, ?, ?)`,
			profileID, displayName, norm,
		)
		if err != nil {
			return 0, err
		}
		id, err = res.LastInsertId()
		if err != nil {
			return 0, err
		}
		nameToID[norm] = id
		return id, nil
	}

	for _, sk := range skills {
		if _, err := ensure(sk.Name); err != nil {
			return err
		}
	}
	for _, cl := range claims {
		if _, err := ensure(cl.Name); err != nil {
			return err
		}
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM goal_requirements WHERE profile_id = ?`, profileID); err != nil {
		return err
	}
	for _, sk := range skills {
		id, err := ensure(sk.Name)
		if err != nil {
			return err
		}
		lvl := sk.TargetLevel
		if lvl < learning.LevelLearning {
			lvl = learning.LevelLearning
		}
		if lvl > learning.LevelStrong {
			lvl = learning.LevelStrong
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO goal_requirements (profile_id, custom_skill_id, target_level) VALUES (?, ?, ?)`,
			profileID, id, int(lvl),
		); err != nil {
			return err
		}
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM skill_prerequisites WHERE profile_id = ?`, profileID); err != nil {
		return err
	}
	for _, e := range edges {
		beforeID, err := ensure(e.Before)
		if err != nil {
			return err
		}
		afterID, err := ensure(e.After)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT OR IGNORE INTO skill_prerequisites (profile_id, before_custom_id, after_custom_id) VALUES (?, ?, ?)`,
			profileID, beforeID, afterID,
		); err != nil {
			return err
		}
	}

	for _, cl := range claims {
		id, err := ensure(cl.Name)
		if err != nil {
			return err
		}
		lvl := cl.Level
		if lvl < learning.LevelNone {
			lvl = learning.LevelNone
		}
		if lvl > learning.LevelStrong {
			lvl = learning.LevelStrong
		}
		years := cl.Years
		if years < 0 {
			years = 0
		}
		if years > 60 {
			years = 60
		}
		var rowID int64
		err = tx.QueryRowContext(ctx, `
			SELECT id FROM profile_skills
			WHERE profile_id = ? AND custom_skill_id = ? AND graph_skill_id IS NULL`,
			profileID, id,
		).Scan(&rowID)
		switch {
		case err == nil:
			_, err = tx.ExecContext(ctx, `
				UPDATE profile_skills SET level = ?, years = ? WHERE id = ?`,
				int(lvl), years, rowID,
			)
		case err == sql.ErrNoRows:
			_, err = tx.ExecContext(ctx, `
				INSERT INTO profile_skills (profile_id, custom_skill_id, level, years) VALUES (?, ?, ?, ?)`,
				profileID, id, int(lvl), years,
			)
		default:
			return err
		}
		if err != nil {
			return err
		}
	}

	if _, err := tx.ExecContext(ctx, `UPDATE profiles SET use_ai_graph = 1 WHERE id = ?`, profileID); err != nil {
		return err
	}
	return tx.Commit()
}
