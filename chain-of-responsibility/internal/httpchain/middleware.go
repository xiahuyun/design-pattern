package httpchain

import (
	"context"
	"log"
	"net/http"
	"sync"
	"time"
)

type contextKey string

const userKey contextKey = "user"

func UserFromContext(ctx context.Context) (string, bool) {
	user, ok := ctx.Value(userKey).(string)
	return user, ok
}

func Logging() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			sw := newStatusWriter(w)

			next.ServeHTTP(sw, r)

			log.Printf("[Logging] method=%s path=%s status=%d cost=%s",
				r.Method, r.URL.Path, sw.status, time.Since(start))
		})
	}
}

func Auth() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user := r.Header.Get("X-User")
			if user == "" {
				// 短路：认证失败，不再调用 next。
				WriteJSON(w, http.StatusUnauthorized, map[string]string{
					"error": "unauthorized: missing X-User",
				})
				return
			}

			ctx := context.WithValue(r.Context(), userKey, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

type UserRateLimiter struct {
	mu      sync.Mutex
	limit   int
	counts  map[string]int
	resetAt time.Time
}

func NewUserRateLimiter(limit int) *UserRateLimiter {
	return &UserRateLimiter{
		limit:   limit,
		counts:  make(map[string]int),
		resetAt: time.Now().Add(time.Minute),
	}
}

func (rl *UserRateLimiter) Allow(user string) (bool, int) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	if time.Now().After(rl.resetAt) {
		rl.counts = make(map[string]int)
		rl.resetAt = time.Now().Add(time.Minute)
	}

	rl.counts[user]++
	current := rl.counts[user]
	return current <= rl.limit, current
}

func RateLimit(rl *UserRateLimiter) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := UserFromContext(r.Context())
			if !ok {
				// 这里表示链路组装顺序不正确（RateLimit 在 Auth 之前）。
				WriteJSON(w, http.StatusInternalServerError, map[string]string{
					"error": "internal error: user missing in context",
				})
				return
			}

			allowed, current := rl.Allow(user)
			if !allowed {
				// 短路：限流失败，不再调用 next。
				WriteJSON(w, http.StatusTooManyRequests, map[string]any{
					"error": "too many requests",
					"user":  user,
					"count": current,
				})
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
