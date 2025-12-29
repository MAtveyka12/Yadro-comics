package middleware

import (
	"net/http"
	"sync"

	"golang.org/x/time/rate"
)

type rateLimiter struct {
	limiter *rate.Limiter
}

var (
	rateLimiters = make(map[int]*rateLimiter)
	rateMutex    sync.Mutex
)

func getRateLimiter(rps int) *rateLimiter {
	rateMutex.Lock()
	defer rateMutex.Unlock()

	if limiter, exists := rateLimiters[rps]; exists {
		return limiter
	}

	burst := rps / 10
	if burst < 5 {
		burst = 5
	}

	if burst > 50 {
		burst = 50
	}

	limiter := &rateLimiter{
		limiter: rate.NewLimiter(rate.Limit(rps), burst),
	}

	rateLimiters[rps] = limiter

	return limiter
}

func Rate(next http.HandlerFunc, rps int) http.HandlerFunc {
	limiter := getRateLimiter(rps)

	return func(w http.ResponseWriter, r *http.Request) {
		if err := limiter.limiter.Wait(r.Context()); err != nil {
			http.Error(w, http.StatusText(http.StatusTooManyRequests), http.StatusTooManyRequests)
			return
		}

		next(w, r)
	}
}
