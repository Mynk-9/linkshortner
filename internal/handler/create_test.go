package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/linkshortner/internal/auth"
	"github.com/linkshortner/internal/cache/mock_cache"
	"github.com/linkshortner/internal/config"
	"github.com/linkshortner/internal/service"
	"github.com/linkshortner/internal/store/mock_store"
	"go.uber.org/mock/gomock"
)

func TestCreateHandler(t *testing.T) {
	restore := config.SetForTest(&config.Config{
		Shortener: config.ShortenerConfig{
			MinCustomShortLength: 5,
			BlockedWords:         []string{},
		},
	})
	defer restore()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	ms := mock_store.NewMockStore(ctrl)
	mc := mock_cache.NewMockCache(ctrl)

	ms.EXPECT().Exists(gomock.Any(), gomock.Any()).Return(false, nil).AnyTimes()
	ms.EXPECT().Set(gomock.Any(), gomock.Any(), "https://example.com", "test-user").Return(nil)
	mc.EXPECT().Set(gomock.Any(), gomock.Any(), "https://example.com")

	svc := service.New(ms, mc)
	h := Create(svc)

	body := `{"long_url":"https://example.com"}`
	req := httptest.NewRequest("PUT", "/new", bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer test-token")
	req = req.WithContext(auth.WithUser(req.Context(), "test-user"))
	w := httptest.NewRecorder()
	h(w, req)
	if w.Code != http.StatusCreated {
		t.Errorf("got %d: %s", w.Code, w.Body.String())
	}
}
