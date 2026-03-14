package middleware

import (
	"net/http"
	"sync"

	"github.com/linkshortner/internal/logging"
	"go.uber.org/zap"
)

type KillSwitch struct {
	mu      sync.RWMutex
	enabled bool
}

func NewKillSwitch(initial bool) *KillSwitch {
	return &KillSwitch{enabled: initial}
}

func (k *KillSwitch) On() bool {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.enabled
}

func (k *KillSwitch) Toggle() bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.enabled = !k.enabled
	return k.enabled
}

func KillSwitchMiddleware(k *KillSwitch, skipPath string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == skipPath {
			next.ServeHTTP(w, r)
			return
		}
		if k.On() {
			logging.L().Info("request blocked by kill switch", zap.String("path", r.URL.Path), zap.String("method", r.Method))
			http.Error(w, "service temporarily disabled", http.StatusServiceUnavailable)
			return
		}
		next.ServeHTTP(w, r)
	})
}
