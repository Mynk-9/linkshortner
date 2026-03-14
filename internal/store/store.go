package store

//go:generate mockgen -source=store.go -destination=mock_store/mock_store.go -package=mock_store

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("not found")

type Store interface {
	Get(ctx context.Context, shortURL string) (longURL string, err error)
	Set(ctx context.Context, shortURL, longURL, createdBy string) error
	Exists(ctx context.Context, shortURL string) (bool, error)
	Close() error
}
