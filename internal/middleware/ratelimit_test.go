package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRateLimiter_GlobalOnly(t *testing.T) {
	limiter := NewRateLimiter(2, 2)
	if !limiter.Allow("1.2.3.4") {
		t.Error("first request should be allowed")
	}
	if !limiter.Allow("5.6.7.8") {
		t.Error("second request should be allowed")
	}
	if limiter.Allow("9.10.11.12") {
		t.Error("third request should be denied (global limit 2)")
	}
}

func TestRateLimitMiddleware(t *testing.T) {
	limiter := NewRateLimiter(1, 1)
	h := RateLimit(limiter, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	req := httptest.NewRequest("GET", "/", nil)
	w1 := httptest.NewRecorder()
	h(w1, req)
	if w1.Code != 200 {
		t.Errorf("first request: got %d", w1.Code)
	}
	w2 := httptest.NewRecorder()
	h(w2, req)
	if w2.Code != http.StatusTooManyRequests {
		t.Errorf("second request: got %d", w2.Code)
	}
}
