package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestKillSwitch_Toggle(t *testing.T) {
	ks := NewKillSwitch(false)
	if ks.On() {
		t.Error("initial should be off")
	}
	ks.Toggle()
	if !ks.On() {
		t.Error("after toggle should be on")
	}
}

func TestKillSwitchMiddleware_SkipsPath(t *testing.T) {
	ks := NewKillSwitch(true)
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true; w.WriteHeader(200) })
	h := KillSwitchMiddleware(ks, "/kill", next)

	req := httptest.NewRequest("PUT", "/kill", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if !called {
		t.Error("next should be called for /kill")
	}
	if w.Code != 200 {
		t.Errorf("got %d", w.Code)
	}
}

func TestKillSwitchMiddleware_BlocksWhenOn(t *testing.T) {
	ks := NewKillSwitch(true)
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	h := KillSwitchMiddleware(ks, "/kill", next)

	req := httptest.NewRequest("GET", "/other", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("got %d", w.Code)
	}
}
