package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/linkshortner/internal/store"
)

func TestSQLiteStore(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.db")
	s, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()

	_, err = s.Get(ctx, "abcd")
	if err != store.ErrNotFound {
		t.Errorf("Get missing: want ErrNotFound, got %v", err)
	}

	if err := s.Set(ctx, "abcd", "https://example.com", ""); err != nil {
		t.Fatal(err)
	}
	long, err := s.Get(ctx, "abcd")
	if err != nil || long != "https://example.com" {
		t.Errorf("Get: got %q, %v", long, err)
	}

	exists, err := s.Exists(ctx, "abcd")
	if err != nil || !exists {
		t.Errorf("Exists: got %v, %v", exists, err)
	}
	exists, _ = s.Exists(ctx, "none")
	if exists {
		t.Error("Exists(none) should be false")
	}

	if err := s.Set(ctx, "abcd", "https://other.com", "user1"); err != nil {
		t.Fatal(err)
	}
	long, _ = s.Get(ctx, "abcd")
	if long != "https://other.com" {
		t.Errorf("after replace: got %q", long)
	}
}
