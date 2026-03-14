package cache

//go:generate mockgen -source=cache.go -destination=mock_cache/mock_cache.go -package=mock_cache

import "context"

type Cache interface {
	Get(ctx context.Context, key string) (value string, ok bool)
	Set(ctx context.Context, key, value string)
	Delete(ctx context.Context, key string)
}
