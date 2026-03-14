package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/linkshortner/internal/store"
	_ "modernc.org/sqlite"
)

type SQLiteStore struct {
	db *sql.DB
}

func New(path string) (store.Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if _, err = db.Exec(CreateTable); err != nil {
		db.Close()
		return nil, err
	}
	if _, err = db.Exec(CreateIndexShortURL); err != nil {
		db.Close()
		return nil, err
	}
	return &SQLiteStore{db: db}, nil
}

func (s *SQLiteStore) Get(ctx context.Context, shortURL string) (string, error) {
	var longURL string
	err := s.db.QueryRowContext(ctx, GetByShortURL, shortURL).Scan(&longURL)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", store.ErrNotFound
		}
		return "", err
	}
	return longURL, nil
}

func (s *SQLiteStore) Set(ctx context.Context, shortURL, longURL, createdBy string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	id := uuid.New().String()
	_, err := s.db.ExecContext(ctx, UpsertLink, id, shortURL, longURL, now, createdBy)
	return err
}

func (s *SQLiteStore) Exists(ctx context.Context, shortURL string) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, ExistsByShortURL, shortURL).Scan(&n)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (s *SQLiteStore) Close() error {
	return s.db.Close()
}

var _ store.Store = (*SQLiteStore)(nil)
