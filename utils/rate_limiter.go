package utils

import (
	"fmt"
	"net/http"
	"os"
	"strconv"

	"golang.org/x/time/rate"
)

var limiter *rate.Limiter

func InitRateLimiter() error {
	limitStr := os.Getenv("RATE_LIMIT")
	burstStr := os.Getenv("RATE_BURST")

	if limitStr == "" || burstStr == "" {
		return fmt.Errorf("RATE_LIMIT and RATE_BURST must be set")
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		return fmt.Errorf("invalid RATE_LIMIT: %q", limitStr)
	}

	burst, err := strconv.Atoi(burstStr)
	if err != nil || burst <= 0 {
		return fmt.Errorf("invalid RATE_BURST: %q", burstStr)
	}

	limiter = rate.NewLimiter(rate.Limit(limit), burst)
	return nil
}

func RateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !limiter.Allow() {
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
