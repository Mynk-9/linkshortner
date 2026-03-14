package handler

import (
	"encoding/json"
	"net/http"

	"github.com/linkshortner/internal/auth"
	"github.com/linkshortner/internal/logging"
	"github.com/linkshortner/internal/service"
	"go.uber.org/zap"
)

type createRequest struct {
	LongURL string `json:"long_url"`
	Short   string `json:"short,omitempty"`
}

type createResponse struct {
	ShortURL string `json:"short_url"`
}

func Create(svc *service.Shortener) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			logging.L().Info("create rejected: method not allowed", zap.String("method", r.Method), zap.String("path", r.URL.Path))
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req createRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			logging.L().Error("create rejected: invalid request body", zap.Error(err), zap.String("path", r.URL.Path))
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}
		if req.LongURL == "" {
			logging.L().Info("create rejected: missing long_url", zap.String("path", r.URL.Path))
			http.Error(w, "long_url required", http.StatusBadRequest)
			return
		}
		user := auth.User(r.Context())
		short, err := svc.Create(r.Context(), req.LongURL, req.Short)
		if err != nil {
			logging.L().Error(
				"create failed",
				zap.String("user", user),
				zap.String("requested_short", req.Short),
				zap.String("long_url", req.LongURL),
				zap.Error(err),
			)
			switch err {
			case service.ErrCustomTooShort, service.ErrInvalidShort:
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			case service.ErrBlockedWord:
				http.Error(w, err.Error(), http.StatusConflict)
				return
			default:
				http.Error(w, "internal error", http.StatusInternalServerError)
				return
			}
		}
		logging.L().Info(
			"short link created",
			zap.String("user", user),
			zap.String("short", short),
			zap.String("long_url", req.LongURL),
		)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(createResponse{ShortURL: short})
	}
}
