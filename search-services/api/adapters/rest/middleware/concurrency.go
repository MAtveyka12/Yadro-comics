package middleware

import (
	"net/http"
	"sync"
)

type concurrencyLimiter struct {
	semaphore chan struct{}
}

func newConcurrencyLimiter(limit int) *concurrencyLimiter {
	return &concurrencyLimiter{
		semaphore: make(chan struct{}, limit),
	}
}

func (cl *concurrencyLimiter) acquire() bool {
	select {
	case cl.semaphore <- struct{}{}:
		return true
	default:
		return false
	}
}

func (cl *concurrencyLimiter) release() {
	<-cl.semaphore
}

var (
	concurrencyLimiters = make(map[int]*concurrencyLimiter)
	limitersMutex       sync.Mutex
)

func getConcurrencyLimiter(limit int) *concurrencyLimiter {
	limitersMutex.Lock()
	defer limitersMutex.Unlock()

	if limiter, exists := concurrencyLimiters[limit]; exists {
		return limiter
	}

	limiter := newConcurrencyLimiter(limit)
	concurrencyLimiters[limit] = limiter
	return limiter
}

func Concurrency(next http.HandlerFunc, limit int) http.HandlerFunc {
	limiter := getConcurrencyLimiter(limit)

	return func(w http.ResponseWriter, r *http.Request) {
		if !limiter.acquire() {
			http.Error(w, http.StatusText(http.StatusServiceUnavailable), http.StatusServiceUnavailable)
			return
		}
		defer limiter.release()

		next(w, r)
	}
}
