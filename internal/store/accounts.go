package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

const DemoAccountEmail = "demo@demo.com"

var ErrEmailExists = errors.New("email already registered")

func NormalizeEmail(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

func (s *Store) RegisterEmail(ctx context.Context, email string) error {
	email = NormalizeEmail(email)
	if email == "" {
		return errors.New("email required")
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO accounts (email) VALUES (?)`, email)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return ErrEmailExists
		}
		return err
	}
	return nil
}

func (s *Store) EnsureDemoAccount(ctx context.Context) error {
	ok, err := s.HasEmail(ctx, DemoAccountEmail)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	return s.RegisterEmail(ctx, DemoAccountEmail)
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
	_, err = tx.ExecContext(ctx, `INSERT INTO accounts (email) VALUES (?)`, DemoAccountEmail)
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
