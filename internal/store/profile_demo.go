package store

import (
	"context"
	"database/sql"
)

// ProfileIsDemo reports whether the profile row is marked as the demo profile.
func (s *Store) ProfileIsDemo(ctx context.Context, profileID int64) (bool, error) {
	var isDemo int
	err := s.db.QueryRowContext(ctx, `SELECT is_demo FROM profiles WHERE id = ?`, profileID).Scan(&isDemo)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return isDemo != 0, nil
}
