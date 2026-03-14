package handler

import (
	"net/http"

	"github.com/linkshortner/internal/logging"
	"github.com/linkshortner/internal/service"
	"github.com/linkshortner/internal/store"
	"go.uber.org/zap"
)

func Redirect(svc *service.Shortener) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			logging.L().Info("redirect rejected: method not allowed", zap.String("method", r.Method), zap.String("path", r.URL.Path))
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		short := r.URL.Path
		if len(short) > 0 && short[0] == '/' {
			short = short[1:]
		}
		if short == "" {
			logging.L().Info("redirect not found: empty short code")
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		longURL, err := svc.Resolve(r.Context(), short)
		if err != nil {
			if err == store.ErrNotFound {
				logging.L().Info("redirect not found", zap.String("short", short))
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			logging.L().Error("redirect resolve failed", zap.String("short", short), zap.Error(err))
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		logging.L().Info("redirect resolved", zap.String("short", short), zap.String("long_url", longURL))
		http.Redirect(w, r, longURL, http.StatusFound)
	}
}
