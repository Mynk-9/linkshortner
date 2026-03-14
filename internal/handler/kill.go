package handler

import (
	"encoding/json"
	"net/http"

	"github.com/linkshortner/internal/auth"
	"github.com/linkshortner/internal/logging"
	"github.com/linkshortner/internal/middleware"
	"go.uber.org/zap"
)

func Kill(ks *middleware.KillSwitch) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut && r.Method != http.MethodPost {
			logging.L().Info("kill switch rejected: method not allowed", zap.String("method", r.Method))
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		on := ks.Toggle()
		logging.L().Info("kill switch toggled", zap.String("user", auth.User(r.Context())), zap.Bool("enabled", on))
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]bool{"kill_switch_on": on})
	}
}
