package middleware

import (
	"net/http"

	"golang.org/x/time/rate"
)

type RateLimiter struct {
	limiter *rate.Limiter
}

func NewRateLimiter(rpm, burst int) *RateLimiter {
	limitPerSecond := rate.Limit(float64(rpm) / 60.0)
	return &RateLimiter{
		limiter: rate.NewLimiter(limitPerSecond, burst),
	}
}

func (r *RateLimiter) Allow(_ string) bool {
	return r.limiter.Allow()
}

func RateLimit(limiter *RateLimiter, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		ip := req.RemoteAddr
		if f := req.Header.Get("X-Forwarded-For"); f != "" {
			ip = f
		}
		if !limiter.Allow(ip) {
			http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
			return
		}
		next(w, req)
	}
}

// GlobalRateLimit wraps next with a global rate limit (no per-IP state).
func GlobalRateLimit(limiter *RateLimiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !limiter.Allow(r.RemoteAddr) {
			http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
