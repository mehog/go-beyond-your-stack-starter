package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/mehog/go-beyond-your-stack/internal/learning"
)

func displayNameFromEmail(email string) string {
	local := email
	if i := strings.Index(email, "@"); i > 0 {
		local = email[:i]
	}
	local = strings.TrimSpace(local)
	if local == "" {
		return "Learner"
	}
	return strings.ToUpper(local[:1]) + local[1:]
}

func (s *Store) ProfileExists(ctx context.Context, id int64) (bool, error) {
	if id <= 0 {
		return false, nil
	}
	var one int
	err := s.db.QueryRowContext(ctx, `SELECT 1 FROM profiles WHERE id = ? LIMIT 1`, id).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (s *Store) ProfileIDForEmail(ctx context.Context, email string) (int64, error) {
	email = NormalizeEmail(email)
	var id sql.NullInt64
	err := s.db.QueryRowContext(ctx, `SELECT profile_id FROM accounts WHERE email = ?`, email).Scan(&id)
	if err == sql.ErrNoRows {
		return 0, ErrEmailNotFound
	}
	if err != nil {
		return 0, err
	}
	if !id.Valid || id.Int64 <= 0 {
		return 0, errors.New("account has no profile")
	}
	return id.Int64, nil
}

func (s *Store) RegisterAccount(ctx context.Context, email string) (int64, error) {
	email = NormalizeEmail(email)
	if email == "" {
		return 0, errors.New("email required")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	pid, err := insertStarterProfileTx(ctx, tx, displayNameFromEmail(email))
	if err != nil {
		return 0, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO accounts (email, profile_id) VALUES (?, ?)`, email, pid)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return 0, ErrEmailExists
		}
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return pid, nil
}

func insertStarterProfileTx(ctx context.Context, tx *sql.Tx, displayName string) (int64, error) {
	goalText, _ := learning.GoalTemplateText("project")
	res, err := tx.ExecContext(ctx, `
		INSERT INTO profiles (display_name, goal_type, goal_text, daily_budget_minutes)
		VALUES (?, 'project', ?, 20)`,
		displayName, goalText,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) LinkDemoAccountProfile(ctx context.Context, demoProfileID int64) error {
	if err := s.EnsureDemoAccount(ctx); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx,
		`UPDATE accounts SET profile_id = ? WHERE email = ?`,
		demoProfileID, DemoAccountEmail,
	)
	return err
}

func (s *Store) backfillAccountProfiles(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, `SELECT email FROM accounts WHERE profile_id IS NULL`)
	if err != nil {
		return err
	}
	defer rows.Close()
	var emails []string
	for rows.Next() {
		var email string
		if err := rows.Scan(&email); err != nil {
			return err
		}
		emails = append(emails, email)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, email := range emails {
		if email == DemoAccountEmail {
			pid, err := s.EnsureDemoProfile(ctx)
			if err != nil {
				return err
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE accounts SET profile_id = ? WHERE email = ?`, pid, email); err != nil {
				return err
			}
			continue
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		pid, err := insertStarterProfileTx(ctx, tx, displayNameFromEmail(email))
		if err != nil {
			_ = tx.Rollback()
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE accounts SET profile_id = ? WHERE email = ?`, pid, email); err != nil {
			_ = tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}
