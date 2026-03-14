package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/linkshortner/internal/cache/mock_cache"
	"github.com/linkshortner/internal/config"
	"github.com/linkshortner/internal/service"
	"github.com/linkshortner/internal/store"
	"github.com/linkshortner/internal/store/mock_store"
	"go.uber.org/mock/gomock"
)

func TestRedirect_EmptyPathNotFound(t *testing.T) {
	restore := config.SetForTest(&config.Config{
		Shortener: config.ShortenerConfig{},
	})
	defer restore()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	ms := mock_store.NewMockStore(ctrl)
	mc := mock_cache.NewMockCache(ctrl)
	svc := service.New(ms, mc)
	h := Redirect(svc)

	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	h(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("got %d", w.Code)
	}
}

func TestRedirect_Resolves(t *testing.T) {
	restore := config.SetForTest(&config.Config{
		Shortener: config.ShortenerConfig{},
	})
	defer restore()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	ms := mock_store.NewMockStore(ctrl)
	mc := mock_cache.NewMockCache(ctrl)

	mc.EXPECT().Get(gomock.Any(), "abcd").Return("", false)
	ms.EXPECT().Get(gomock.Any(), "abcd").Return("https://example.com", nil)
	mc.EXPECT().Set(gomock.Any(), "abcd", "https://example.com")

	svc := service.New(ms, mc)
	h := Redirect(svc)

	req := httptest.NewRequest("GET", "/abcd", nil)
	w := httptest.NewRecorder()
	h(w, req)
	if w.Code != http.StatusFound {
		t.Errorf("got %d", w.Code)
	}
	if loc := w.Header().Get("Location"); loc != "https://example.com" {
		t.Errorf("Location: %q", loc)
	}
}

func TestRedirect_NotFound(t *testing.T) {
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

	svc := service.New(ms, mc)
	h := Redirect(svc)

	req := httptest.NewRequest("GET", "/wxyz", nil)
	w := httptest.NewRecorder()
	h(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("got %d", w.Code)
	}
}
