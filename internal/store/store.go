package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/mehog/go-beyond-your-stack/internal/learning"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	if _, err := s.db.Exec(schema); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	_, _ = s.db.Exec(`ALTER TABLE path_snapshots ADD COLUMN previous_json TEXT`)
	_, _ = s.db.Exec(`ALTER TABLE accounts ADD COLUMN profile_id INTEGER REFERENCES profiles(id)`)
	_, _ = s.db.Exec(`ALTER TABLE profiles ADD COLUMN is_demo INTEGER NOT NULL DEFAULT 0`)
	_, _ = s.db.Exec(`ALTER TABLE profiles ADD COLUMN use_ai_graph INTEGER NOT NULL DEFAULT 0`)
	_, _ = s.db.Exec(`
		CREATE TABLE IF NOT EXISTS skill_prerequisites (
			profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
			before_custom_id INTEGER NOT NULL REFERENCES custom_skills(id) ON DELETE CASCADE,
			after_custom_id INTEGER NOT NULL REFERENCES custom_skills(id) ON DELETE CASCADE,
			PRIMARY KEY (profile_id, before_custom_id, after_custom_id)
		)`)
	if _, err := s.db.Exec(lessonsSchema); err != nil {
		return fmt.Errorf("migrate lessons: %w", err)
	}
	if _, err := s.db.Exec(knowledgeChecksSchema); err != nil {
		return fmt.Errorf("migrate knowledge_checks: %w", err)
	}
	if _, err := s.db.Exec(goalValidationsSchema); err != nil {
		return fmt.Errorf("migrate goal_validations: %w", err)
	}
	ctx := context.Background()
	if err := s.EnsureDemoAccount(ctx); err != nil {
		return err
	}
	if err := s.backfillAccountProfiles(ctx); err != nil {
		return err
	}
	return s.backfillDemoProfileFlag(ctx)
}

func (s *Store) backfillDemoProfileFlag(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE profiles SET is_demo = 1
		WHERE id = (SELECT profile_id FROM accounts WHERE email = ? LIMIT 1)`,
		DemoAccountEmail,
	)
	return err
}

type Profile struct {
	ID                 int64
	DisplayName        string
	GoalType           string
	GoalText           string
	DailyBudgetMinutes int
	IsDemo             bool
	UseAIGraph         bool
}

type DashboardState struct {
	Profile           Profile
	ProfileSkills     map[learning.SkillKey]learning.ProfileSkill
	Requirements      []learning.Requirement
	Additions         []learning.Requirement
	Waivers           map[learning.SkillKey]struct{}
	Completions       map[learning.SkillKey]struct{}
	CustomNames       map[int64]string
	SnapshotKeys      []learning.SkillKey
	DiffBaselineKeys  []learning.SkillKey
	PendingProposal   *AdvisorProposal
	CustomPrereqEdges []learning.Edge
}

type AdvisorProposal struct {
	ID      int64
	Payload []byte
	Status  string
}

func (s *Store) EnsureDemoProfile(ctx context.Context) (int64, error) {
	var linked sql.NullInt64
	err := s.db.QueryRowContext(ctx,
		`SELECT profile_id FROM accounts WHERE email = ? LIMIT 1`, DemoAccountEmail).Scan(&linked)
	if err == nil && linked.Valid && linked.Int64 > 0 {
		return linked.Int64, nil
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM profiles`).Scan(&count); err != nil {
		return 0, err
	}
	if count > 0 {
		var id int64
		if err := s.db.QueryRowContext(ctx, `SELECT id FROM profiles ORDER BY id LIMIT 1`).Scan(&id); err != nil {
			return 0, err
		}
		_ = s.LinkDemoAccountProfile(ctx, id)
		return id, nil
	}
	return s.seedDemo(ctx)
}

// ResetDemo deletes all profiles (cascades related rows) and re-seeds the demo profile.
func (s *Store) ResetDemo(ctx context.Context) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM accounts`); err != nil {
		return 0, fmt.Errorf("reset accounts: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM profiles`); err != nil {
		return 0, fmt.Errorf("reset profiles: %w", err)
	}
	pid, err := seedDemoTx(ctx, tx)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return pid, nil
}

func (s *Store) seedDemo(ctx context.Context) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	pid, err := seedDemoTx(ctx, tx)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return pid, nil
}

func seedDemoTx(ctx context.Context, tx *sql.Tx) (int64, error) {
	res, err := tx.ExecContext(ctx, `
		INSERT INTO profiles (display_name, goal_type, goal_text, daily_budget_minutes, is_demo)
		VALUES (?, 'project', ?, 20, 1)`,
		"Demo Developer",
		"Build a production-ready Go HTTP API",
	)
	if err != nil {
		return 0, err
	}
	pid, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	type seedSkill struct {
		graphID int64
		level   learning.Level
		years   float64
	}
	for _, sk := range []seedSkill{
		{1, learning.LevelWorking, 4},
		{4, learning.LevelWorking, 3},
		{5, learning.LevelWorking, 3},
		{233, learning.LevelLearning, 2},
	} {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO profile_skills (profile_id, graph_skill_id, level, years) VALUES (?, ?, ?, ?)`,
			pid, sk.graphID, int(sk.level), sk.years,
		); err != nil {
			return 0, err
		}
	}

	reqs, _ := learning.GoalTemplateRequirements("project")
	if err := insertGoalRequirementsTx(ctx, tx, pid, reqs); err != nil {
		return 0, err
	}
	if err := ensureDemoAccountTx(ctx, tx); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE accounts SET profile_id = ? WHERE email = ?`,
		pid, DemoAccountEmail,
	); err != nil {
		return 0, err
	}
	return pid, nil
}

func insertGoalRequirementsTx(ctx context.Context, tx *sql.Tx, profileID int64, reqs []learning.Requirement) error {
	for _, gr := range reqs {
		if gr.Key.GraphID == 0 {
			continue
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO goal_requirements (profile_id, graph_skill_id, target_level) VALUES (?, ?, ?)`,
			profileID, gr.Key.GraphID, int(gr.TargetLevel),
		); err != nil {
			return err
		}
	}
	return nil
}

// ReplaceGoalRequirements replaces all goal_requirements rows for a profile.
func (s *Store) ReplaceGoalRequirements(ctx context.Context, profileID int64, reqs []learning.Requirement) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM goal_requirements WHERE profile_id = ?`, profileID); err != nil {
		return err
	}
	if err := insertGoalRequirementsTx(ctx, tx, profileID, reqs); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) LoadDashboard(ctx context.Context, profileID int64) (*DashboardState, error) {
	var p Profile
	var isDemo, useAIGraph int
	err := s.db.QueryRowContext(ctx, `
		SELECT id, display_name, goal_type, goal_text, daily_budget_minutes, is_demo, use_ai_graph FROM profiles WHERE id = ?`, profileID).
		Scan(&p.ID, &p.DisplayName, &p.GoalType, &p.GoalText, &p.DailyBudgetMinutes, &isDemo, &useAIGraph)
	if err != nil {
		return nil, err
	}
	p.IsDemo = isDemo != 0
	p.UseAIGraph = useAIGraph != 0

	customNames, err := s.loadCustomNames(ctx, profileID)
	if err != nil {
		return nil, err
	}
	profileSkills, err := s.loadProfileSkills(ctx, profileID)
	if err != nil {
		return nil, err
	}
	reqs, err := s.loadRequirements(ctx, profileID, `goal_requirements`)
	if err != nil {
		return nil, err
	}
	adds, err := s.loadRequirements(ctx, profileID, `user_additions`)
	if err != nil {
		return nil, err
	}
	waivers, err := s.loadWaivers(ctx, profileID)
	if err != nil {
		return nil, err
	}
	completions, err := s.loadCompletions(ctx, profileID)
	if err != nil {
		return nil, err
	}
	snapshot, baseline, err := s.loadPathSnapshots(ctx, profileID)
	if err != nil {
		return nil, err
	}
	prop, err := s.loadPendingProposal(ctx, profileID)
	if err != nil {
		return nil, err
	}
	var customEdges []learning.Edge
	if p.UseAIGraph {
		customEdges, err = s.LoadSkillPrerequisites(ctx, profileID)
		if err != nil {
			return nil, err
		}
	}

	return &DashboardState{
		Profile:           p,
		ProfileSkills:     profileSkills,
		Requirements:      reqs,
		Additions:         adds,
		Waivers:           waivers,
		Completions:       completions,
		CustomNames:       customNames,
		SnapshotKeys:      snapshot,
		DiffBaselineKeys:  baseline,
		PendingProposal:   prop,
		CustomPrereqEdges: customEdges,
	}, nil
}

func (s *Store) loadCustomNames(ctx context.Context, profileID int64) (map[int64]string, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, display_name FROM custom_skills WHERE profile_id = ?`, profileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[int64]string)
	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		out[id] = name
	}
	return out, rows.Err()
}

func (s *Store) loadProfileSkills(ctx context.Context, profileID int64) (map[learning.SkillKey]learning.ProfileSkill, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT graph_skill_id, custom_skill_id, level, years FROM profile_skills WHERE profile_id = ?`, profileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[learning.SkillKey]learning.ProfileSkill)
	for rows.Next() {
		var graphID, customID sql.NullInt64
		var level int
		var years float64
		if err := rows.Scan(&graphID, &customID, &level, &years); err != nil {
			return nil, err
		}
		key := keyFromNull(graphID, customID)
		out[key] = learning.ProfileSkill{Key: key, Level: learning.Level(level), Years: years}
	}
	return out, rows.Err()
}

func (s *Store) loadRequirements(ctx context.Context, profileID int64, table string) ([]learning.Requirement, error) {
	q := fmt.Sprintf(`SELECT graph_skill_id, custom_skill_id, target_level FROM %s WHERE profile_id = ?`, table)
	rows, err := s.db.QueryContext(ctx, q, profileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []learning.Requirement
	for rows.Next() {
		var graphID, customID sql.NullInt64
		var level int
		if err := rows.Scan(&graphID, &customID, &level); err != nil {
			return nil, err
		}
		out = append(out, learning.Requirement{Key: keyFromNull(graphID, customID), TargetLevel: learning.Level(level)})
	}
	return out, rows.Err()
}

func (s *Store) loadWaivers(ctx context.Context, profileID int64) (map[learning.SkillKey]struct{}, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT graph_skill_id, custom_skill_id FROM waivers WHERE profile_id = ?`, profileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[learning.SkillKey]struct{})
	for rows.Next() {
		var graphID, customID sql.NullInt64
		if err := rows.Scan(&graphID, &customID); err != nil {
			return nil, err
		}
		out[keyFromNull(graphID, customID)] = struct{}{}
	}
	return out, rows.Err()
}

func (s *Store) loadCompletions(ctx context.Context, profileID int64) (map[learning.SkillKey]struct{}, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT graph_skill_id, custom_skill_id FROM completions WHERE profile_id = ?`, profileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[learning.SkillKey]struct{})
	for rows.Next() {
		var graphID, customID sql.NullInt64
		if err := rows.Scan(&graphID, &customID); err != nil {
			return nil, err
		}
		out[keyFromNull(graphID, customID)] = struct{}{}
	}
	return out, rows.Err()
}

func (s *Store) loadPathSnapshots(ctx context.Context, profileID int64) (snapshot, baseline []learning.SkillKey, err error) {
	var current, previous sql.NullString
	err = s.db.QueryRowContext(ctx, `
		SELECT snapshot_json, previous_json FROM path_snapshots WHERE profile_id = ?`, profileID).
		Scan(&current, &previous)
	if err == sql.ErrNoRows {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	if current.Valid {
		snapshot, err = unmarshalSkillKeys(current.String)
		if err != nil {
			return nil, nil, err
		}
	}
	if previous.Valid && previous.String != "" {
		baseline, err = unmarshalSkillKeys(previous.String)
		if err != nil {
			return nil, nil, err
		}
	}
	return snapshot, baseline, nil
}

func unmarshalSkillKeys(raw string) ([]learning.SkillKey, error) {
	var keys []learning.SkillKey
	if err := json.Unmarshal([]byte(raw), &keys); err != nil {
		return nil, err
	}
	return keys, nil
}

func (s *Store) loadPendingProposal(ctx context.Context, profileID int64) (*AdvisorProposal, error) {
	var p AdvisorProposal
	err := s.db.QueryRowContext(ctx, `
		SELECT id, payload_json, status FROM advisor_proposals
		WHERE profile_id = ? AND status = 'pending' ORDER BY id DESC LIMIT 1`, profileID).
		Scan(&p.ID, &p.Payload, &p.Status)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func keyFromNull(graphID, customID sql.NullInt64) learning.SkillKey {
	if graphID.Valid {
		return learning.GraphKey(graphID.Int64)
	}
	return learning.CustomKey(customID.Int64)
}

func (s *Store) UpdateProfile(ctx context.Context, p Profile) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE profiles SET display_name=?, goal_type=?, goal_text=?, daily_budget_minutes=? WHERE id=?`,
		p.DisplayName, p.GoalType, p.GoalText, p.DailyBudgetMinutes, p.ID,
	)
	return err
}

func (s *Store) AddGraphRequirement(ctx context.Context, profileID, graphID int64, target learning.Level) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO user_additions (profile_id, graph_skill_id, target_level) VALUES (?, ?, ?)`,
		profileID, graphID, int(target),
	); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) WaiveGraphSkill(ctx context.Context, profileID, graphID int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `
		INSERT OR IGNORE INTO waivers (profile_id, graph_skill_id) VALUES (?, ?)`, profileID, graphID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) CompleteStep(ctx context.Context, profileID int64, key learning.SkillKey) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if key.GraphID != 0 {
		_, err = tx.ExecContext(ctx, `
			INSERT OR REPLACE INTO completions (profile_id, graph_skill_id, completed_at) VALUES (?, ?, ?)`,
			profileID, key.GraphID, time.Now().UTC().Format(time.RFC3339),
		)
	} else {
		_, err = tx.ExecContext(ctx, `
			INSERT OR REPLACE INTO completions (profile_id, custom_skill_id, completed_at) VALUES (?, ?, ?)`,
			profileID, key.CustomID, time.Now().UTC().Format(time.RFC3339),
		)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

// SavePathOrder persists path order. When baseline is non-nil, previous_json is set to baseline
// (used when accepting advisor reorder). Otherwise, when order changes, the prior snapshot
// becomes previous_json.
func (s *Store) SavePathOrder(ctx context.Context, profileID int64, keys []learning.SkillKey, baseline []learning.SkillKey) error {
	current, existingBaseline, err := s.loadPathSnapshots(ctx, profileID)
	if err != nil {
		return err
	}
	newRaw, err := json.Marshal(keys)
	if err != nil {
		return err
	}
	var prevRaw sql.NullString
	if baseline != nil {
		b, err := json.Marshal(baseline)
		if err != nil {
			return err
		}
		prevRaw = sql.NullString{String: string(b), Valid: true}
	} else if !skillKeysEqual(current, keys) {
		if len(current) > 0 {
			b, err := json.Marshal(current)
			if err != nil {
				return err
			}
			prevRaw = sql.NullString{String: string(b), Valid: true}
		} else if len(existingBaseline) > 0 {
			b, err := json.Marshal(existingBaseline)
			if err != nil {
				return err
			}
			prevRaw = sql.NullString{String: string(b), Valid: true}
		}
	} else if len(existingBaseline) > 0 {
		b, err := json.Marshal(existingBaseline)
		if err != nil {
			return err
		}
		prevRaw = sql.NullString{String: string(b), Valid: true}
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO path_snapshots (profile_id, snapshot_json, previous_json) VALUES (?, ?, ?)
		ON CONFLICT(profile_id) DO UPDATE SET
			snapshot_json=excluded.snapshot_json,
			previous_json=excluded.previous_json`,
		profileID, string(newRaw), prevRaw,
	)
	return err
}

func skillKeysEqual(a, b []learning.SkillKey) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (s *Store) SaveProposal(ctx context.Context, profileID int64, payload []byte) (int64, error) {
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO advisor_proposals (profile_id, payload_json, status) VALUES (?, ?, 'pending')`,
		profileID, string(payload),
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) PendingProposalPayload(ctx context.Context, proposalID int64) ([]byte, error) {
	var payload string
	err := s.db.QueryRowContext(ctx, `
		SELECT payload_json FROM advisor_proposals WHERE id = ? AND status = 'pending'`, proposalID).
		Scan(&payload)
	if err != nil {
		return nil, err
	}
	return []byte(payload), nil
}

func (s *Store) MarkProposalStatus(ctx context.Context, proposalID int64, status string) error {
	res, err := s.db.ExecContext(ctx, `
		UPDATE advisor_proposals SET status = ? WHERE id = ? AND status = 'pending'`, status, proposalID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *Store) ResolveProposal(ctx context.Context, proposalID int64, status string) ([]byte, error) {
	raw, err := s.PendingProposalPayload(ctx, proposalID)
	if err != nil {
		return nil, err
	}
	if err := s.MarkProposalStatus(ctx, proposalID, status); err != nil {
		return nil, err
	}
	return raw, nil
}

func (s *Store) ApplyWaiveFromProposal(ctx context.Context, profileID int64, graphID int64) error {
	return s.WaiveGraphSkill(ctx, profileID, graphID)
}
