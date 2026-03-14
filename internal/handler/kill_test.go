package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/linkshortner/internal/middleware"
)

func TestKill_Toggle(t *testing.T) {
	ks := middleware.NewKillSwitch(false)
	h := Kill(ks)

	req := httptest.NewRequest("PUT", "/kill", nil)
	w := httptest.NewRecorder()
	h(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("got %d", w.Code)
	}
	if !ks.On() {
		t.Error("kill switch should be on after toggle")
	}

	w2 := httptest.NewRecorder()
	h(w2, httptest.NewRequest("PUT", "/kill", nil))
	if w2.Code != http.StatusOK {
		t.Errorf("got %d", w2.Code)
	}
	if ks.On() {
		t.Error("kill switch should be off after second toggle")
	}
}
