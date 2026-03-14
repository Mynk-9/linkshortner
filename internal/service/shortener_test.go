package service

import (
	"context"
	"errors"
	"testing"

	"github.com/linkshortner/internal/auth"
	"github.com/linkshortner/internal/cache/mock_cache"
	"github.com/linkshortner/internal/config"
	"github.com/linkshortner/internal/store"
	"github.com/linkshortner/internal/store/mock_store"
	"go.uber.org/mock/gomock"
)

func TestShortener_Resolve(t *testing.T) {
	restore := config.SetForTest(&config.Config{
		Shortener: config.ShortenerConfig{MinCustomShortLength: 5},
	})
	defer restore()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	ms := mock_store.NewMockStore(ctrl)
	mc := mock_cache.NewMockCache(ctrl)

	ms.EXPECT().Get(gomock.Any(), "abcd").Return("https://example.com", nil)
	mc.EXPECT().Get(gomock.Any(), "abcd").Return("", false)
	mc.EXPECT().Set(gomock.Any(), "abcd", "https://example.com")

	svc := New(ms, mc)
	ctx := context.Background()

	long, err := svc.Resolve(ctx, "abcd")
	if err != nil {
		t.Fatal(err)
	}
	if long != "https://example.com" {
		t.Errorf("got %q", long)
	}
}

func TestShortener_Resolve_NotFound(t *testing.T) {
	restore := config.SetForTest(&config.Config{
		Shortener: config.ShortenerConfig{},
	})
	defer restore()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	ms := mock_store.NewMockStore(ctrl)
	mc := mock_cache.NewMockCache(ctrl)

	mc.EXPECT().Get(gomock.Any(), "wxyz").Return("", false)
	ms.EXPECT().Get(gomock.Any(), "wxyz").Return("", store.ErrNotFound)

	svc := New(ms, mc)
	ctx := context.Background()

	_, err := svc.Resolve(ctx, "wxyz")
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("got %v", err)
	}
}

func TestShortener_Resolve_ShortValueStillResolves(t *testing.T) {
	restore := config.SetForTest(&config.Config{
		Shortener: config.ShortenerConfig{},
	})
	defer restore()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	ms := mock_store.NewMockStore(ctrl)
	mc := mock_cache.NewMockCache(ctrl)

	mc.EXPECT().Get(gomock.Any(), "xy").Return("", false)
	ms.EXPECT().Get(gomock.Any(), "xy").Return("https://xy.com", nil)
	mc.EXPECT().Set(gomock.Any(), "xy", "https://xy.com")

	svc := New(ms, mc)
	ctx := context.Background()

	got, err := svc.Resolve(ctx, "xy")
	if err != nil {
		t.Fatal(err)
	}
	if got != "https://xy.com" {
		t.Errorf("got %q", got)
	}
}

func TestShortener_Create_RandomShort(t *testing.T) {
	restore := config.SetForTest(&config.Config{
		Shortener: config.ShortenerConfig{
			MinCustomShortLength: 5, RandomShortLength: 6,
			BlockedWords: []string{},
		},
	})
	defer restore()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	ms := mock_store.NewMockStore(ctrl)
	mc := mock_cache.NewMockCache(ctrl)

	ms.EXPECT().Exists(gomock.Any(), gomock.Any()).Return(false, nil)
	ms.EXPECT().Set(gomock.Any(), gomock.Any(), "https://foo.com", "user1").Return(nil)
	mc.EXPECT().Set(gomock.Any(), gomock.Any(), "https://foo.com")

	svc := New(ms, mc)
	ctx := auth.WithUser(context.Background(), "user1")

	short, err := svc.Create(ctx, "https://foo.com", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(short) < 4 {
		t.Errorf("short too short: %q", short)
	}
}

func TestShortener_Create_CustomShort(t *testing.T) {
	restore := config.SetForTest(&config.Config{
		Shortener: config.ShortenerConfig{
			MinCustomShortLength: 5,
			BlockedWords: []string{},
		},
	})
	defer restore()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	ms := mock_store.NewMockStore(ctrl)
	mc := mock_cache.NewMockCache(ctrl)

	ms.EXPECT().Set(gomock.Any(), "mycustom", "https://bar.com", "user1").Return(nil)
	mc.EXPECT().Set(gomock.Any(), "mycustom", "https://bar.com")

	svc := New(ms, mc)
	ctx := auth.WithUser(context.Background(), "user1")

	custom, err := svc.Create(ctx, "https://bar.com", "mycustom")
	if err != nil {
		t.Fatal(err)
	}
	if custom != "mycustom" {
		t.Errorf("got %q", custom)
	}
}

func TestShortener_Create_BlockedWord(t *testing.T) {
	restore := config.SetForTest(&config.Config{
		Shortener: config.ShortenerConfig{
			MinCustomShortLength: 5,
			BlockedWords: []string{"admin"},
		},
	})
	defer restore()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	ms := mock_store.NewMockStore(ctrl)
	mc := mock_cache.NewMockCache(ctrl)

	svc := New(ms, mc)
	ctx := context.Background()

	_, err := svc.Create(ctx, "https://x.com", "admin")
	if err != ErrBlockedWord {
		t.Errorf("want ErrBlockedWord, got %v", err)
	}
}

func TestShortener_Create_CustomTooShort(t *testing.T) {
	restore := config.SetForTest(&config.Config{
		Shortener: config.ShortenerConfig{
			MinCustomShortLength: 5,
			BlockedWords: []string{},
		},
	})
	defer restore()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	ms := mock_store.NewMockStore(ctrl)
	mc := mock_cache.NewMockCache(ctrl)

	svc := New(ms, mc)
	ctx := context.Background()

	_, err := svc.Create(ctx, "https://x.com", "ab")
	if err != ErrCustomTooShort {
		t.Errorf("want ErrCustomTooShort, got %v", err)
	}
}
