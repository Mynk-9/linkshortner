package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/linkshortner/internal/auth"
	"github.com/linkshortner/internal/config"
	"github.com/linkshortner/internal/logging"
	"go.uber.org/zap"
)

func Auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c := config.Get()
		if c.Auth.Token == "" {
			logging.L().Error("auth rejected: token not configured")
			http.Error(w, "auth not configured", http.StatusUnauthorized)
			return
		}
		key := []byte(c.Auth.Token)
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			logging.L().Info("auth rejected: missing authorization header", zap.String("path", r.URL.Path))
			http.Error(w, "missing authorization", http.StatusUnauthorized)
			return
		}
		if !strings.HasPrefix(authHeader, "Bearer ") {
			logging.L().Info("auth rejected: invalid authorization prefix", zap.String("path", r.URL.Path))
			http.Error(w, "invalid authorization", http.StatusUnauthorized)
			return
		}
		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return key, nil
		})
		if err != nil || !token.Valid {
			logging.L().Info("auth rejected: invalid jwt", zap.String("path", r.URL.Path), zap.Error(err))
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if exp, err := token.Claims.GetExpirationTime(); err == nil && exp != nil && exp.Time.Before(time.Now()) {
			logging.L().Info("auth rejected: expired jwt", zap.String("path", r.URL.Path))
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		claims, _ := token.Claims.(jwt.MapClaims)
		sub, _ := claims["sub"].(string)
		logging.L().Info("auth accepted", zap.String("user", sub), zap.String("path", r.URL.Path))
		r = r.WithContext(auth.WithUser(r.Context(), sub))
		next(w, r)
	}
}
