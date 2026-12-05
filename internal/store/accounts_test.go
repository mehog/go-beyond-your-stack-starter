package store

import (
	"context"
	"path/filepath"
	"testing"
)

func TestEnsureDemoAccount(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	if err := s.EnsureDemoAccount(ctx); err != nil {
		t.Fatal(err)
	}
	ok, err := s.HasEmail(ctx, DemoAccountEmail)
	if err != nil || !ok {
		t.Fatalf("demo account missing: ok=%v err=%v", ok, err)
	}
	if err := s.EnsureDemoAccount(ctx); err != nil {
		t.Fatal("idempotent ensure")
	}
}
