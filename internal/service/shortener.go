package service

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	"github.com/linkshortner/internal/auth"
	"github.com/linkshortner/internal/cache"
	"github.com/linkshortner/internal/config"
	"github.com/linkshortner/internal/store"
	"github.com/linkshortner/pkg/base62"
)

func validShortRegex(minLen int) *regexp.Regexp {
	return regexp.MustCompile(`^[a-zA-Z0-9_-]{` + strconv.Itoa(minLen) + `,}$`)
}

type Shortener struct {
	store store.Store
	cache cache.Cache

	blockedWords   map[string]struct{}
	minCustom      int
	randomShortLen int
	validShortRe   *regexp.Regexp
}

func New(store store.Store, cache cache.Cache) *Shortener {
	c := config.Get()
	blockedWords := make(map[string]struct{})
	for _, w := range c.Shortener.BlockedWords {
		blockedWords[strings.ToLower(w)] = struct{}{}
	}
	minCustom := c.Shortener.MinCustomShortLength
	randomShortLen := c.Shortener.RandomShortLength
	validShortRe := validShortRegex(minCustom)

	return &Shortener{store: store, cache: cache, blockedWords: blockedWords, minCustom: minCustom, randomShortLen: randomShortLen, validShortRe: validShortRe}
}

func (s *Shortener) Resolve(ctx context.Context, shortURL string) (string, error) {
	if v, ok := s.cache.Get(ctx, shortURL); ok {
		return v, nil
	}
	longURL, err := s.store.Get(ctx, shortURL)
	if err != nil {
		return "", err
	}
	s.cache.Set(ctx, shortURL, longURL)
	return longURL, nil
}

func (s *Shortener) Create(ctx context.Context, longURL, customShort string) (string, error) {
	var short string
	if customShort != "" {
		if len(customShort) < s.minCustom {
			return "", ErrCustomTooShort
		}
		if !s.validShortRe.MatchString(customShort) {
			return "", ErrInvalidShort
		}
		if _, ok := s.blockedWords[strings.ToLower(customShort)]; ok {
			return "", ErrBlockedWord
		}
		short = customShort
	} else {
		for {
			var err error
			short, err = base62.Random(s.randomShortLen)
			if err != nil {
				return "", err
			}
			exists, _ := s.store.Exists(ctx, short)
			if !exists {
				break
			}
		}
	}
	createdBy := auth.User(ctx)
	if err := s.store.Set(ctx, short, longURL, createdBy); err != nil {
		return "", err
	}
	s.cache.Set(ctx, short, longURL)
	return short, nil
}
