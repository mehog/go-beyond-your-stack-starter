package store

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
)

const lessonsSchema = `
CREATE TABLE IF NOT EXISTS lesson_sets (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
	skill_key TEXT NOT NULL,
	status TEXT NOT NULL CHECK (status IN ('generating','ready','failed')),
	model TEXT NOT NULL DEFAULT '',
	prompt_version TEXT NOT NULL DEFAULT '',
	error TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL DEFAULT (datetime('now')),
	updated_at TEXT NOT NULL DEFAULT (datetime('now')),
	UNIQUE (profile_id, skill_key)
);
CREATE TABLE IF NOT EXISTS lessons (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	lesson_set_id INTEGER NOT NULL REFERENCES lesson_sets(id) ON DELETE CASCADE,
	ordinal INTEGER NOT NULL,
	title TEXT NOT NULL,
	summary TEXT NOT NULL,
	body_md TEXT NOT NULL,
	est_minutes INTEGER NOT NULL,
	created_at TEXT NOT NULL DEFAULT (datetime('now')),
	UNIQUE (lesson_set_id, ordinal)
)`

// Lesson set statuses.
const (
	LessonSetGenerating = "generating"
	LessonSetReady      = "ready"
	LessonSetFailed     = "failed"
)

// ErrLessonsInProgress means another generation for this step is running.
var ErrLessonsInProgress = errors.New("lessons are already being generated for this step")

// ErrLessonsExist means lessons exist and replace was not requested.
var ErrLessonsExist = errors.New("lessons already exist for this step")

type LessonSet struct {
	ID            int64
	ProfileID     int64
	SkillKey      string
	Status        string
	Model         string
	PromptVersion string
	Error         string
	UpdatedAt     string
}

type Lesson struct {
	ID         int64
	Ordinal    int
	Title      string
	Summary    string
	BodyMD     string
	EstMinutes int
}

// LoadLessonSet returns the set and its lessons, or ok=false if none.
func (s *Store) LoadLessonSet(ctx context.Context, profileID int64, skillKey string) (LessonSet, []Lesson, bool, error) {
	var ls LessonSet
	err := s.db.QueryRowContext(ctx, `
		SELECT id, profile_id, skill_key, status, model, prompt_version, error, updated_at
		FROM lesson_sets WHERE profile_id = ? AND skill_key = ?`, profileID, skillKey,
	).Scan(&ls.ID, &ls.ProfileID, &ls.SkillKey, &ls.Status, &ls.Model, &ls.PromptVersion, &ls.Error, &ls.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return LessonSet{}, nil, false, nil
	}
	if err != nil {
		return LessonSet{}, nil, false, err
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, ordinal, title, summary, body_md, est_minutes
		FROM lessons WHERE lesson_set_id = ? ORDER BY ordinal`, ls.ID)
	if err != nil {
		return LessonSet{}, nil, false, err
	}
	defer rows.Close()
	var out []Lesson
	for rows.Next() {
		var l Lesson
		if err := rows.Scan(&l.ID, &l.Ordinal, &l.Title, &l.Summary, &l.BodyMD, &l.EstMinutes); err != nil {
			return LessonSet{}, nil, false, err
		}
		out = append(out, l)
	}
	return ls, out, true, rows.Err()
}

// BeginLessonGeneration claims the step for generation. A set stuck in
// "generating" longer than staleAfterSeconds is treated as abandoned.
func (s *Store) BeginLessonGeneration(ctx context.Context, profileID int64, skillKey string, replace bool, staleAfterSeconds int) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var status string
	var stale bool
	err = tx.QueryRowContext(ctx, `
		SELECT status, updated_at < datetime('now', ?)
		FROM lesson_sets WHERE profile_id = ? AND skill_key = ?`,
		staleSeconds(staleAfterSeconds), profileID, skillKey,
	).Scan(&status, &stale)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO lesson_sets (profile_id, skill_key, status) VALUES (?, ?, 'generating')`,
			profileID, skillKey); err != nil {
			return err
		}
	case err != nil:
		return err
	default:
		if status == LessonSetGenerating && !stale {
			return ErrLessonsInProgress
		}
		if status == LessonSetReady && !replace {
			return ErrLessonsExist
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE lesson_sets SET status = 'generating', error = '', updated_at = datetime('now')
			WHERE profile_id = ? AND skill_key = ?`, profileID, skillKey); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func staleSeconds(n int) string {
	if n <= 0 {
		n = 120
	}
	return "-" + strconv.Itoa(n) + " seconds"
}

// SaveLessons replaces the step's lessons in one transaction and marks the set ready.
func (s *Store) SaveLessons(ctx context.Context, profileID int64, skillKey, model, promptVersion string, lessons []Lesson) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var setID int64
	if err := tx.QueryRowContext(ctx, `
		SELECT id FROM lesson_sets WHERE profile_id = ? AND skill_key = ?`, profileID, skillKey,
	).Scan(&setID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM lessons WHERE lesson_set_id = ?`, setID); err != nil {
		return err
	}
	for i, l := range lessons {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO lessons (lesson_set_id, ordinal, title, summary, body_md, est_minutes)
			VALUES (?, ?, ?, ?, ?, ?)`,
			setID, i+1, l.Title, l.Summary, l.BodyMD, l.EstMinutes); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE lesson_sets SET status = 'ready', model = ?, prompt_version = ?, error = '',
			updated_at = datetime('now') WHERE id = ?`, model, promptVersion, setID); err != nil {
		return err
	}
	return tx.Commit()
}

// FailLessonGeneration marks the set failed. Existing lessons (from an earlier
// successful run) are kept, so a failed regenerate does not lose content.
func (s *Store) FailLessonGeneration(ctx context.Context, profileID int64, skillKey, msg string) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE lesson_sets SET
			status = CASE WHEN EXISTS (SELECT 1 FROM lessons WHERE lesson_set_id = lesson_sets.id)
				THEN 'ready' ELSE 'failed' END,
			error = ?, updated_at = datetime('now')
		WHERE profile_id = ? AND skill_key = ?`, msg, profileID, skillKey)
	return err
}
