package chain

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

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

type RateLimitHandler struct {
	BaseHandler
	limiter *UserRateLimiter
}

func NewRateLimitHandler(limit int) *RateLimitHandler {
	return &RateLimitHandler{
		limiter: NewUserRateLimiter(limit),
	}
}

func (h *RateLimitHandler) Handle(ctx *Context) error {
	user, ok := ctx.GetValue("user")
	if !ok {
		ctx.Response.StatusCode = 500
		ctx.Response.Message = "internal error: user missing in context"
		return errors.New("rate limit check failed: missing user")
	}

	allowed, current := h.limiter.Allow(user)
	if !allowed {
		ctx.Response.StatusCode = 429
		ctx.Response.Message = "too many requests"
		return fmt.Errorf("rate limit exceeded: user=%s count=%d", user, current)
	}

	fmt.Printf("[RateLimit] pass user=%q count=%d\n", user, current)
	return h.CallNext(ctx)
}
