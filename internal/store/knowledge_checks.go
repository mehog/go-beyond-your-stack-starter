package store

import (
	"context"
	"database/sql"
	"errors"
)

const knowledgeChecksSchema = `
CREATE TABLE IF NOT EXISTS knowledge_checks (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	lesson_id INTEGER NOT NULL REFERENCES lessons(id) ON DELETE CASCADE,
	profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
	kind TEXT NOT NULL CHECK (kind IN ('quiz','flashcards')),
	html TEXT NOT NULL,
	html_sha256 TEXT NOT NULL,
	model TEXT NOT NULL,
	prompt_version TEXT NOT NULL,
	created_at TEXT NOT NULL DEFAULT (datetime('now'))
);
CREATE INDEX IF NOT EXISTS knowledge_checks_lesson ON knowledge_checks (lesson_id, profile_id);
CREATE TABLE IF NOT EXISTS knowledge_check_attempts (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	check_id INTEGER NOT NULL REFERENCES knowledge_checks(id) ON DELETE CASCADE,
	score INTEGER NOT NULL CHECK (score >= 0),
	total INTEGER NOT NULL CHECK (total > 0 AND score <= total),
	created_at TEXT NOT NULL DEFAULT (datetime('now'))
)`

// ErrNotFound is returned when a row does not exist or belongs to another profile.
var ErrNotFound = errors.New("not found")

// OwnedLesson is a lesson with its step, loaded only for the owning profile.
type OwnedLesson struct {
	Lesson
	SkillKey string
}

type KnowledgeCheck struct {
	ID            int64
	LessonID      int64
	Kind          string
	HTML          string
	HTMLSHA256    string
	Model         string
	PromptVersion string
	CreatedAt     string
	Attempts      int
	LastScore     *int
	LastTotal     *int
	BestScore     *int
}

// LoadOwnedLesson returns the lesson if it belongs to profileID.
func (s *Store) LoadOwnedLesson(ctx context.Context, profileID, lessonID int64) (OwnedLesson, error) {
	var l OwnedLesson
	err := s.db.QueryRowContext(ctx, `
		SELECT l.id, l.ordinal, l.title, l.summary, l.body_md, l.est_minutes, ls.skill_key
		FROM lessons l JOIN lesson_sets ls ON ls.id = l.lesson_set_id
		WHERE l.id = ? AND ls.profile_id = ?`, lessonID, profileID,
	).Scan(&l.ID, &l.Ordinal, &l.Title, &l.Summary, &l.BodyMD, &l.EstMinutes, &l.SkillKey)
	if errors.Is(err, sql.ErrNoRows) {
		return OwnedLesson{}, ErrNotFound
	}
	return l, err
}

// CreateKnowledgeCheck stores a generated check and returns its id.
func (s *Store) CreateKnowledgeCheck(ctx context.Context, profileID int64, c KnowledgeCheck) (int64, error) {
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO knowledge_checks (lesson_id, profile_id, kind, html, html_sha256, model, prompt_version)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		c.LessonID, profileID, c.Kind, c.HTML, c.HTMLSHA256, c.Model, c.PromptVersion)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

const checkSelect = `
	SELECT c.id, c.lesson_id, c.kind, c.html, c.html_sha256, c.model, c.prompt_version, c.created_at,
		(SELECT COUNT(*) FROM knowledge_check_attempts a WHERE a.check_id = c.id),
		(SELECT a.score FROM knowledge_check_attempts a WHERE a.check_id = c.id ORDER BY a.id DESC LIMIT 1),
		(SELECT a.total FROM knowledge_check_attempts a WHERE a.check_id = c.id ORDER BY a.id DESC LIMIT 1),
		(SELECT MAX(a.score) FROM knowledge_check_attempts a WHERE a.check_id = c.id)
	FROM knowledge_checks c`

func scanCheck(sc interface{ Scan(...any) error }) (KnowledgeCheck, error) {
	var c KnowledgeCheck
	var last, total, best sql.NullInt64
	if err := sc.Scan(&c.ID, &c.LessonID, &c.Kind, &c.HTML, &c.HTMLSHA256, &c.Model, &c.PromptVersion, &c.CreatedAt,
		&c.Attempts, &last, &total, &best); err != nil {
		return KnowledgeCheck{}, err
	}
	c.LastScore, c.LastTotal, c.BestScore = nullInt(last), nullInt(total), nullInt(best)
	return c, nil
}

func nullInt(n sql.NullInt64) *int {
	if !n.Valid {
		return nil
	}
	v := int(n.Int64)
	return &v
}

// LoadKnowledgeCheck returns a check owned by profileID.
func (s *Store) LoadKnowledgeCheck(ctx context.Context, profileID, checkID int64) (KnowledgeCheck, error) {
	c, err := scanCheck(s.db.QueryRowContext(ctx, checkSelect+` WHERE c.id = ? AND c.profile_id = ?`, checkID, profileID))
	if errors.Is(err, sql.ErrNoRows) {
		return KnowledgeCheck{}, ErrNotFound
	}
	return c, err
}

// ListKnowledgeChecks returns a lesson's checks for profileID, newest first.
func (s *Store) ListKnowledgeChecks(ctx context.Context, profileID, lessonID int64) ([]KnowledgeCheck, error) {
	rows, err := s.db.QueryContext(ctx, checkSelect+` WHERE c.lesson_id = ? AND c.profile_id = ? ORDER BY c.id DESC`, lessonID, profileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []KnowledgeCheck
	for rows.Next() {
		c, err := scanCheck(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// AddKnowledgeCheckAttempt records a score for a check owned by profileID.
func (s *Store) AddKnowledgeCheckAttempt(ctx context.Context, profileID, checkID int64, score, total int) error {
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO knowledge_check_attempts (check_id, score, total)
		SELECT id, ?, ? FROM knowledge_checks WHERE id = ? AND profile_id = ?`,
		score, total, checkID, profileID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
