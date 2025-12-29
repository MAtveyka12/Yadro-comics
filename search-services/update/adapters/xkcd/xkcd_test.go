package xkcd_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"yadro.com/course/update/adapters/xkcd"
	"yadro.com/course/update/core"
)

func TestNewClient(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		url         string
		timeout     time.Duration
		expectError bool
	}{
		{
			name:        "success",
			url:         "https://xkcd.com",
			timeout:     time.Second,
			expectError: false,
		},
		{
			name:        "empty url",
			url:         "",
			timeout:     time.Second,
			expectError: true,
		},
		{
			name:        "url with trailing slash",
			url:         "https://xkcd.com/",
			timeout:     time.Second,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client, err := xkcd.NewClient(tt.url, tt.timeout, slog.Default())

			if tt.expectError {
				require.Error(t, err)
				assert.Nil(t, client)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, client)
			}
		})
	}
}

func TestClient_LastID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		setupServer   func() *httptest.Server
		expectedID    int
		expectError   bool
		errorContains string
	}{
		{
			name: "success",
			setupServer: func() *httptest.Server {
				return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path == "/info.0.json" {
						resp := map[string]interface{}{
							"num":        10,
							"img":        "https://xkcd.com/10/test.png",
							"title":      "Test Comic",
							"safe_title": "Test Comic Safe",
							"transcript": "Test transcript",
							"alt":        "Test alt",
						}
						w.Header().Set("Content-Type", "application/json")
						_ = json.NewEncoder(w).Encode(resp)
					} else {
						w.WriteHeader(http.StatusNotFound)
					}
				}))
			},
			expectedID:  10,
			expectError: false,
		},
		{
			name: "server error",
			setupServer: func() *httptest.Server {
				return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusInternalServerError)
				}))
			},
			expectError:   true,
			errorContains: "unexpected status",
		},
		{
			name: "invalid json",
			setupServer: func() *httptest.Server {
				return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte("invalid json"))
				}))
			},
			expectError:   true,
			errorContains: "decode response",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := tt.setupServer()
			defer server.Close()

			client, err := xkcd.NewClient(server.URL, 5*time.Second, slog.Default())
			require.NoError(t, err)

			ctx := context.Background()
			lastID, err := client.LastID(ctx)

			if tt.expectError {
				require.Error(t, err)
				if tt.errorContains != "" {
					assert.Contains(t, err.Error(), tt.errorContains)
				}
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expectedID, lastID)
			}
		})
	}
}

func TestClient_Get(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		comicID       int
		setupServer   func() *httptest.Server
		validate      func(*testing.T, core.XKCDInfo)
		expectError   bool
		errorContains string
	}{
		{
			name:    "success",
			comicID: 1,
			setupServer: func() *httptest.Server {
				return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path == "/1/info.0.json" {
						resp := map[string]interface{}{
							"num":        1,
							"img":        "https://xkcd.com/1/test.png",
							"title":      "Test Comic",
							"safe_title": "Test Comic Safe",
							"transcript": "Test transcript",
							"alt":        "Test alt",
						}
						w.Header().Set("Content-Type", "application/json")
						_ = json.NewEncoder(w).Encode(resp)
					} else {
						w.WriteHeader(http.StatusNotFound)
					}
				}))
			},
			validate: func(t *testing.T, info core.XKCDInfo) {
				assert.Equal(t, 1, info.ID)
				assert.Equal(t, "https://xkcd.com/1/test.png", info.URL)
				assert.Equal(t, "Test Comic", info.Title)
				assert.Equal(t, "Test Comic Safe", info.SafeTitle)
				assert.Equal(t, "Test transcript", info.Transcript)
				assert.Equal(t, "Test alt", info.Alt)
			},
			expectError: false,
		},
		{
			name:    "server error with retry",
			comicID: 2,
			setupServer: func() *httptest.Server {
				attempts := 0
				return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					attempts++
					if attempts < 3 {
						w.WriteHeader(http.StatusInternalServerError)
						return
					}
					if r.URL.Path == "/2/info.0.json" {
						resp := map[string]interface{}{
							"num":        2,
							"img":        "https://xkcd.com/2/test.png",
							"title":      "Test Comic 2",
							"safe_title": "Test Comic 2 Safe",
							"transcript": "Test transcript 2",
							"alt":        "Test alt 2",
						}
						w.Header().Set("Content-Type", "application/json")
						_ = json.NewEncoder(w).Encode(resp)
					}
				}))
			},
			validate: func(t *testing.T, info core.XKCDInfo) {
				assert.Equal(t, 2, info.ID)
				assert.Equal(t, "Test Comic 2", info.Title)
			},
			expectError: false,
		},
		{
			name:    "context cancellation",
			comicID: 3,
			setupServer: func() *httptest.Server {
				return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					time.Sleep(2 * time.Second)
					w.WriteHeader(http.StatusOK)
				}))
			},
			expectError:   true,
			errorContains: "context",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := tt.setupServer()
			defer server.Close()

			client, err := xkcd.NewClient(server.URL, 5*time.Second, slog.Default())
			require.NoError(t, err)

			ctx := context.Background()
			if tt.name == "context cancellation" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, 100*time.Millisecond)
				defer cancel()
			}

			info, err := client.Get(ctx, tt.comicID)

			if tt.expectError {
				require.Error(t, err)
				if tt.errorContains != "" {
					assert.Contains(t, err.Error(), tt.errorContains)
				}
			} else {
				require.NoError(t, err)
				if tt.validate != nil {
					tt.validate(t, info)
				}
			}
		})
	}
}

func TestClient_Get_URLTrimSuffix(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/1/info.0.json" {
			resp := map[string]interface{}{
				"num":        1,
				"img":        "https://xkcd.com/1/test.png",
				"title":      "Test",
				"safe_title": "",
				"transcript": "",
				"alt":        "",
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(resp)
		}
	}))
	defer server.Close()

	client, err := xkcd.NewClient(server.URL+"/", 5*time.Second, slog.Default())
	require.NoError(t, err)

	ctx := context.Background()
	info, err := client.Get(ctx, 1)

	require.NoError(t, err)
	assert.Equal(t, 1, info.ID)
	assert.Equal(t, "Test", info.Title)
}
