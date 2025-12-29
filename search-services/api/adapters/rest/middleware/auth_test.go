package middleware_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"yadro.com/course/api/adapters/rest/middleware"
)

type mockTokenVerifier struct {
	verifyFunc func(token string) error
}

func (m *mockTokenVerifier) Verify(token string) error {
	if m.verifyFunc != nil {
		return m.verifyFunc(token)
	}
	return nil
}

func TestAuth(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		authHeader     string
		setupVerifier  func() middleware.TokenVerifier
		expectedStatus int
		handlerCalled  bool
	}{
		{
			name:       "successful authentication",
			authHeader: "Token valid-token",
			setupVerifier: func() middleware.TokenVerifier {
				return &mockTokenVerifier{
					verifyFunc: func(token string) error {
						if token == "valid-token" {
							return nil
						}
						return errors.New("invalid token")
					},
				}
			},
			expectedStatus: http.StatusOK,
			handlerCalled:  true,
		},
		{
			name:           "missing authorization header",
			authHeader:     "",
			setupVerifier:  func() middleware.TokenVerifier { return &mockTokenVerifier{} },
			expectedStatus: http.StatusUnauthorized,
			handlerCalled:  false,
		},
		{
			name:           "invalid authorization format - no space",
			authHeader:     "Token",
			setupVerifier:  func() middleware.TokenVerifier { return &mockTokenVerifier{} },
			expectedStatus: http.StatusUnauthorized,
			handlerCalled:  false,
		},
		{
			name:           "invalid authorization format - wrong prefix",
			authHeader:     "Bearer token",
			setupVerifier:  func() middleware.TokenVerifier { return &mockTokenVerifier{} },
			expectedStatus: http.StatusUnauthorized,
			handlerCalled:  false,
		},
		{
			name:       "invalid token",
			authHeader: "Token invalid-token",
			setupVerifier: func() middleware.TokenVerifier {
				return &mockTokenVerifier{
					verifyFunc: func(token string) error {
						return errors.New("invalid token")
					},
				}
			},
			expectedStatus: http.StatusUnauthorized,
			handlerCalled:  false,
		},
		{
			name:           "empty token",
			authHeader:     "Token ",
			setupVerifier:  func() middleware.TokenVerifier { return &mockTokenVerifier{} },
			expectedStatus: http.StatusUnauthorized,
			handlerCalled:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			handlerCalled := false
			handler := func(w http.ResponseWriter, r *http.Request) {
				handlerCalled = true
				w.WriteHeader(http.StatusOK)
			}

			verifier := tt.setupVerifier()
			middlewareHandler := middleware.Auth(handler, verifier)

			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}
			w := httptest.NewRecorder()

			middlewareHandler(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			assert.Equal(t, tt.handlerCalled, handlerCalled)
		})
	}
}

