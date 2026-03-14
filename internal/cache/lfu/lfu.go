package lfu

import (
	"context"

	"github.com/dgrijalva/lfu-go"
	"github.com/linkshortner/internal/cache"
)

type LFUCache struct {
	impl *lfu.Cache
}

func New(upperBound, lowerBound int) cache.Cache {
	c := lfu.New()
	c.UpperBound = upperBound
	c.LowerBound = lowerBound
	return &LFUCache{impl: c}
}

func (c *LFUCache) Get(ctx context.Context, key string) (string, bool) {
	v := c.impl.Get(key)
	if v == nil {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}

func (c *LFUCache) Set(ctx context.Context, key, value string) {
	c.impl.Set(key, value)
}

func (c *LFUCache) Delete(ctx context.Context, key string) {
	// dgrijalva/lfu-go does not support per-key delete; no-op
	_ = key
}

var _ cache.Cache = (*LFUCache)(nil)
