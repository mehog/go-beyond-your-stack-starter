package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

const DemoAccountEmail = "demo@demo.com"

var (
	ErrEmailExists   = errors.New("email already registered")
	ErrEmailNotFound = errors.New("email not found")
)

func NormalizeEmail(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

// RegisterEmail is deprecated; use RegisterAccount which also creates a profile row.
func (s *Store) RegisterEmail(ctx context.Context, email string) error {
	_, err := s.RegisterAccount(ctx, email)
	return err
}

func (s *Store) EnsureDemoAccount(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := ensureDemoAccountTx(ctx, tx); err != nil {
		return err
	}
	return tx.Commit()
}

func ensureDemoAccountTx(ctx context.Context, tx *sql.Tx) error {
	var one int
	err := tx.QueryRowContext(ctx, `SELECT 1 FROM accounts WHERE email = ? LIMIT 1`, DemoAccountEmail).Scan(&one)
	if err == nil {
		return nil
	}
	if err != sql.ErrNoRows {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO accounts (email, profile_id) VALUES (?, NULL)`, DemoAccountEmail)
	return err
}

func (s *Store) HasEmail(ctx context.Context, email string) (bool, error) {
	email = NormalizeEmail(email)
	if email == "" {
		return false, nil
	}
	var one int
	err := s.db.QueryRowContext(ctx, `SELECT 1 FROM accounts WHERE email = ? LIMIT 1`, email).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
