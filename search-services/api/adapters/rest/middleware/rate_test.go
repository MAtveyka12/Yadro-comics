package middleware_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"yadro.com/course/api/adapters/rest/middleware"
)

func TestRate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		rps            int
		requests       int
		expectedStatus int
		requestDelay   time.Duration
	}{
		{
			name:           "single request",
			rps:            10,
			requests:       1,
			expectedStatus: http.StatusOK,
			requestDelay:   0,
		},
		{
			name:           "multiple requests within rate limit",
			rps:            10,
			requests:       5,
			expectedStatus: http.StatusOK,
			requestDelay:   100 * time.Millisecond,
		},
		{
			name:           "requests at rate limit",
			rps:            5,
			requests:       5,
			expectedStatus: http.StatusOK,
			requestDelay:   200 * time.Millisecond,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			handler := func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			}

			middlewareHandler := middleware.Rate(handler, tt.rps)

			for i := 0; i < tt.requests; i++ {
				req := httptest.NewRequest(http.MethodGet, "/test", nil)
				req = req.WithContext(context.Background())
				w := httptest.NewRecorder()

				middlewareHandler(w, req)

				assert.Equal(t, tt.expectedStatus, w.Code)

				if tt.requestDelay > 0 && i < tt.requests-1 {
					time.Sleep(tt.requestDelay)
				}
			}
		})
	}
}

func TestRate_ContextCancellation(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	handler := func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}

	middlewareHandler := middleware.Rate(handler, 1)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	middlewareHandler(w, req)

	assert.Equal(t, http.StatusTooManyRequests, w.Code)
}

func TestRate_LimiterReuse(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	handler := func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}

	handler1 := middleware.Rate(handler, 10)
	handler2 := middleware.Rate(handler, 10)

	req1 := httptest.NewRequest(http.MethodGet, "/test1", nil)
	req1 = req1.WithContext(context.Background())
	w1 := httptest.NewRecorder()

	req2 := httptest.NewRequest(http.MethodGet, "/test2", nil)
	req2 = req2.WithContext(context.Background())
	w2 := httptest.NewRecorder()

	handler1(w1, req1)
	handler2(w2, req2)

	assert.Equal(t, http.StatusOK, w1.Code)
	assert.Equal(t, http.StatusOK, w2.Code)
}
