package store

import (
	"context"
	"path/filepath"
	"testing"
)

func TestRegisterAccountProfileNotDemo(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	pid, err := s.RegisterAccount(ctx, "user@example.com")
	if err != nil {
		t.Fatal(err)
	}
	ok, err := s.ProfileIsDemo(ctx, pid)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("expected non-demo profile")
	}
}

func TestSeedDemoProfileIsDemo(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	pid, err := s.EnsureDemoProfile(ctx)
	if err != nil {
		t.Fatal(err)
	}
	ok, err := s.ProfileIsDemo(ctx, pid)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("expected demo profile")
	}
	st, err := s.LoadDashboard(ctx, pid)
	if err != nil {
		t.Fatal(err)
	}
	if !st.Profile.IsDemo {
		t.Fatal("LoadDashboard should set IsDemo")
	}
}
