package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"yadro.com/course/api/adapters/rest/middleware"
)

func TestConcurrency(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		limit          int
		concurrentReqs int
		expectedStatus int
		handlerDelay   time.Duration
	}{
		{
			name:           "single request within limit",
			limit:          100,
			concurrentReqs: 1,
			expectedStatus: http.StatusOK,
			handlerDelay:   10 * time.Millisecond,
		},
		{
			name:           "multiple requests within limit",
			limit:          5,
			concurrentReqs: 5,
			expectedStatus: http.StatusOK,
			handlerDelay:   10 * time.Millisecond,
		},
		{
			name:           "request exceeds limit",
			limit:          2,
			concurrentReqs: 3,
			expectedStatus: http.StatusServiceUnavailable,
			handlerDelay:   50 * time.Millisecond,
		},
		{
			name:           "high concurrency limit",
			limit:          10,
			concurrentReqs: 10,
			expectedStatus: http.StatusOK,
			handlerDelay:   10 * time.Millisecond,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			handler := func(w http.ResponseWriter, r *http.Request) {
				time.Sleep(tt.handlerDelay)
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("OK"))
			}

			middlewareHandler := middleware.Concurrency(handler, tt.limit)

			var wg sync.WaitGroup
			results := make([]int, tt.concurrentReqs)

			for i := 0; i < tt.concurrentReqs; i++ {
				wg.Add(1)
				go func(idx int) {
					defer wg.Done()
					req := httptest.NewRequest(http.MethodGet, "/test", nil)
					w := httptest.NewRecorder()
					middlewareHandler(w, req)
					results[idx] = w.Code
				}(i)
			}

			wg.Wait()

			if tt.concurrentReqs <= tt.limit {
				successCount := 0
				for _, code := range results {
					if code == http.StatusOK {
						successCount++
					}
				}
				assert.Equal(t, tt.concurrentReqs, successCount, "all requests should succeed within limit")
			} else {
				unavailableCount := 0
				for _, code := range results {
					if code == http.StatusServiceUnavailable {
						unavailableCount++
					}
				}
				assert.Greater(t, unavailableCount, 0, "some requests should be rejected when exceeding limit")
			}
		})
	}
}

func TestConcurrency_Release(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	acquired := make(chan bool, 1)
	handler := func(w http.ResponseWriter, r *http.Request) {
		acquired <- true
		time.Sleep(50 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	}

	middlewareHandler := middleware.Concurrency(handler, 1)

	req1 := httptest.NewRequest(http.MethodGet, "/test1", nil)
	w1 := httptest.NewRecorder()

	done := make(chan bool)
	go func() {
		middlewareHandler(w1, req1)
		done <- true
	}()

	<-acquired

	req2 := httptest.NewRequest(http.MethodGet, "/test2", nil)
	w2 := httptest.NewRecorder()
	middlewareHandler(w2, req2)

	assert.Equal(t, http.StatusServiceUnavailable, w2.Code)

	<-done
	assert.Equal(t, http.StatusOK, w1.Code)

	req3 := httptest.NewRequest(http.MethodGet, "/test3", nil)
	w3 := httptest.NewRecorder()
	middlewareHandler(w3, req3)

	assert.Equal(t, http.StatusOK, w3.Code)
}
