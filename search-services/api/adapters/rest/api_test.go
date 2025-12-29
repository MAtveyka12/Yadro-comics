package rest_test

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"yadro.com/course/api/adapters/rest"
	"yadro.com/course/api/adapters/rest/mock"
	"yadro.com/course/api/core"
	coremock "yadro.com/course/api/core/mock"
)

func TestNewPingHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		setupMocks     func(map[string]*coremock.MockPinger)
		expectedStatus int
		validateBody   func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "all services available",
			setupMocks: func(pingers map[string]*coremock.MockPinger) {
				search := coremock.NewMockPinger(gomock.NewController(t))
				search.EXPECT().Ping(gomock.Any()).Return(nil)
				pingers["search"] = search

				update := coremock.NewMockPinger(gomock.NewController(t))
				update.EXPECT().Ping(gomock.Any()).Return(nil)
				pingers["update"] = update
			},
			expectedStatus: http.StatusOK,
			validateBody: func(t *testing.T, w *httptest.ResponseRecorder) {
				var body struct {
					Replies map[string]string `json:"replies"`
				}
				err := json.Unmarshal(w.Body.Bytes(), &body)
				require.NoError(t, err)
				assert.Equal(t, "ok", body.Replies["search"])
				assert.Equal(t, "ok", body.Replies["update"])
			},
		},
		{
			name: "some services unavailable",
			setupMocks: func(pingers map[string]*coremock.MockPinger) {
				search := coremock.NewMockPinger(gomock.NewController(t))
				search.EXPECT().Ping(gomock.Any()).Return(nil)
				pingers["search"] = search

				update := coremock.NewMockPinger(gomock.NewController(t))
				update.EXPECT().Ping(gomock.Any()).Return(errors.New("unavailable"))
				pingers["update"] = update
			},
			expectedStatus: http.StatusOK,
			validateBody: func(t *testing.T, w *httptest.ResponseRecorder) {
				var body struct {
					Replies map[string]string `json:"replies"`
				}
				err := json.Unmarshal(w.Body.Bytes(), &body)
				require.NoError(t, err)
				assert.Equal(t, "ok", body.Replies["search"])
				assert.Equal(t, "unavailable", body.Replies["update"])
			},
		},
		{
			name:           "no services",
			setupMocks:     func(map[string]*coremock.MockPinger) {},
			expectedStatus: http.StatusOK,
			validateBody: func(t *testing.T, w *httptest.ResponseRecorder) {
				var body struct {
					Replies map[string]string `json:"replies"`
				}
				err := json.Unmarshal(w.Body.Bytes(), &body)
				require.NoError(t, err)
				assert.Empty(t, body.Replies)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			pingersMap := make(map[string]core.Pinger)
			mocks := make(map[string]*coremock.MockPinger)

			tt.setupMocks(mocks)

			for name, mockPinger := range mocks {
				pingersMap[name] = mockPinger
			}

			handler := rest.NewPingHandler(slog.Default(), pingersMap)

			req := httptest.NewRequest(http.MethodGet, "/ping", nil)
			w := httptest.NewRecorder()

			handler(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.validateBody != nil {
				tt.validateBody(t, w)
			}
		})
	}
}

func TestNewLoginHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		method         string
		requestBody    string
		setupMocks     func(*mock.MockAuthenticator)
		expectedStatus int
		validateBody   func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name:        "success",
			method:      http.MethodPost,
			requestBody: `{"name":"admin","password":"password"}`,
			setupMocks: func(auth *mock.MockAuthenticator) {
				auth.EXPECT().Login("admin", "password").Return("token123", nil)
			},
			expectedStatus: http.StatusOK,
			validateBody: func(t *testing.T, w *httptest.ResponseRecorder) {
				assert.Equal(t, "token123", strings.TrimSpace(w.Body.String()))
			},
		},
		{
			name:           "wrong method",
			method:         http.MethodGet,
			requestBody:    "",
			setupMocks:     func(*mock.MockAuthenticator) {},
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:           "invalid json",
			method:         http.MethodPost,
			requestBody:    "invalid",
			setupMocks:     func(*mock.MockAuthenticator) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:        "invalid credentials",
			method:      http.MethodPost,
			requestBody: `{"name":"admin","password":"wrong"}`,
			setupMocks: func(auth *mock.MockAuthenticator) {
				auth.EXPECT().Login("admin", "wrong").Return("", errors.New("invalid credentials"))
			},
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockAuth := mock.NewMockAuthenticator(ctrl)
			tt.setupMocks(mockAuth)

			handler := rest.NewLoginHandler(slog.Default(), mockAuth)

			var body io.Reader
			if tt.requestBody != "" {
				body = strings.NewReader(tt.requestBody)
			}
			req := httptest.NewRequest(tt.method, "/login", body)
			w := httptest.NewRecorder()

			handler(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.validateBody != nil {
				tt.validateBody(t, w)
			}
		})
	}
}

func TestNewUpdateHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		setupMocks     func(*coremock.MockUpdater)
		expectedStatus int
	}{
		{
			name: "success",
			setupMocks: func(updater *coremock.MockUpdater) {
				updater.EXPECT().Update(gomock.Any()).Return(nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "update in progress",
			setupMocks: func(updater *coremock.MockUpdater) {
				updater.EXPECT().Update(gomock.Any()).Return(core.ErrUpdateInProgress)
			},
			expectedStatus: http.StatusAccepted,
		},
		{
			name: "internal error",
			setupMocks: func(updater *coremock.MockUpdater) {
				updater.EXPECT().Update(gomock.Any()).Return(errors.New("internal error"))
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockUpdater := coremock.NewMockUpdater(ctrl)
			tt.setupMocks(mockUpdater)

			handler := rest.NewUpdateHandler(slog.Default(), mockUpdater)

			req := httptest.NewRequest(http.MethodPost, "/update", nil)
			w := httptest.NewRecorder()

			handler(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

func TestNewUpdateStatsHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		setupMocks     func(*coremock.MockUpdater)
		expectedStatus int
		validateBody   func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "success",
			setupMocks: func(updater *coremock.MockUpdater) {
				updater.EXPECT().Stats(gomock.Any()).Return(core.UpdateStats{
					WordsTotal:    100,
					WordsUnique:   50,
					ComicsFetched: 10,
					ComicsTotal:   200,
				}, nil)
			},
			expectedStatus: http.StatusOK,
			validateBody: func(t *testing.T, w *httptest.ResponseRecorder) {
				var body struct {
					WordsTotal    int `json:"words_total"`
					WordsUnique   int `json:"words_unique"`
					ComicsFetched int `json:"comics_fetched"`
					ComicsTotal   int `json:"comics_total"`
				}
				err := json.Unmarshal(w.Body.Bytes(), &body)
				require.NoError(t, err)
				assert.Equal(t, 100, body.WordsTotal)
				assert.Equal(t, 50, body.WordsUnique)
				assert.Equal(t, 10, body.ComicsFetched)
				assert.Equal(t, 200, body.ComicsTotal)
			},
		},
		{
			name: "service error",
			setupMocks: func(updater *coremock.MockUpdater) {
				updater.EXPECT().Stats(gomock.Any()).Return(core.UpdateStats{}, errors.New("stats error"))
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockUpdater := coremock.NewMockUpdater(ctrl)
			tt.setupMocks(mockUpdater)

			handler := rest.NewUpdateStatsHandler(slog.Default(), mockUpdater)

			req := httptest.NewRequest(http.MethodGet, "/stats", nil)
			w := httptest.NewRecorder()

			handler(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.validateBody != nil {
				tt.validateBody(t, w)
			}
		})
	}
}

func TestNewUpdateStatusHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		setupMocks     func(*coremock.MockUpdater)
		expectedStatus int
		validateBody   func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "status running",
			setupMocks: func(updater *coremock.MockUpdater) {
				updater.EXPECT().Status(gomock.Any()).Return(core.StatusUpdateRunning, nil)
			},
			expectedStatus: http.StatusOK,
			validateBody: func(t *testing.T, w *httptest.ResponseRecorder) {
				var body struct {
					Status string `json:"status"`
				}
				err := json.Unmarshal(w.Body.Bytes(), &body)
				require.NoError(t, err)
				assert.Equal(t, "running", body.Status)
			},
		},
		{
			name: "status idle",
			setupMocks: func(updater *coremock.MockUpdater) {
				updater.EXPECT().Status(gomock.Any()).Return(core.StatusUpdateIdle, nil)
			},
			expectedStatus: http.StatusOK,
			validateBody: func(t *testing.T, w *httptest.ResponseRecorder) {
				var body struct {
					Status string `json:"status"`
				}
				err := json.Unmarshal(w.Body.Bytes(), &body)
				require.NoError(t, err)
				assert.Equal(t, "idle", body.Status)
			},
		},
		{
			name: "status unknown",
			setupMocks: func(updater *coremock.MockUpdater) {
				updater.EXPECT().Status(gomock.Any()).Return(core.StatusUpdateUnknown, nil)
			},
			expectedStatus: http.StatusOK,
			validateBody: func(t *testing.T, w *httptest.ResponseRecorder) {
				var body struct {
					Status string `json:"status"`
				}
				err := json.Unmarshal(w.Body.Bytes(), &body)
				require.NoError(t, err)
				assert.Equal(t, "unknown", body.Status)
			},
		},
		{
			name: "service error",
			setupMocks: func(updater *coremock.MockUpdater) {
				updater.EXPECT().Status(gomock.Any()).Return(core.StatusUpdateUnknown, errors.New("status error"))
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockUpdater := coremock.NewMockUpdater(ctrl)
			tt.setupMocks(mockUpdater)

			handler := rest.NewUpdateStatusHandler(slog.Default(), mockUpdater)

			req := httptest.NewRequest(http.MethodGet, "/status", nil)
			w := httptest.NewRecorder()

			handler(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.validateBody != nil {
				tt.validateBody(t, w)
			}
		})
	}
}

func TestNewDropHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		setupMocks     func(*coremock.MockUpdater)
		expectedStatus int
	}{
		{
			name: "success",
			setupMocks: func(updater *coremock.MockUpdater) {
				updater.EXPECT().Drop(gomock.Any()).Return(nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "service error",
			setupMocks: func(updater *coremock.MockUpdater) {
				updater.EXPECT().Drop(gomock.Any()).Return(errors.New("drop error"))
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockUpdater := coremock.NewMockUpdater(ctrl)
			tt.setupMocks(mockUpdater)

			handler := rest.NewDropHandler(slog.Default(), mockUpdater)

			req := httptest.NewRequest(http.MethodPost, "/drop", nil)
			w := httptest.NewRecorder()

			handler(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

func TestNewSearchHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		queryParams    string
		setupMocks     func(*coremock.MockSearcher)
		expectedStatus int
		validateBody   func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name:        "success",
			queryParams: "?phrase=test&limit=10",
			setupMocks: func(searcher *coremock.MockSearcher) {
				searcher.EXPECT().Search(gomock.Any(), "test", 10).Return([]core.Comics{
					{ID: 1, URL: "https://xkcd.com/1/"},
					{ID: 2, URL: "https://xkcd.com/2/"},
				}, nil)
			},
			expectedStatus: http.StatusOK,
			validateBody: func(t *testing.T, w *httptest.ResponseRecorder) {
				var body struct {
					Comics []struct {
						ID  int    `json:"id"`
						URL string `json:"url"`
					} `json:"comics"`
					Total int `json:"total"`
				}
				err := json.Unmarshal(w.Body.Bytes(), &body)
				require.NoError(t, err)
				assert.Equal(t, 2, body.Total)
				require.Len(t, body.Comics, 2)
				assert.Equal(t, 1, body.Comics[0].ID)
				assert.Equal(t, "https://xkcd.com/1/", body.Comics[0].URL)
			},
		},
		{
			name:        "default limit",
			queryParams: "?phrase=test",
			setupMocks: func(searcher *coremock.MockSearcher) {
				searcher.EXPECT().Search(gomock.Any(), "test", 10).Return([]core.Comics{}, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "empty phrase",
			queryParams:    "?phrase=",
			setupMocks:     func(*coremock.MockSearcher) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "missing phrase",
			queryParams:    "?limit=10",
			setupMocks:     func(*coremock.MockSearcher) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid limit",
			queryParams:    "?phrase=test&limit=abc",
			setupMocks:     func(*coremock.MockSearcher) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "zero limit",
			queryParams:    "?phrase=test&limit=0",
			setupMocks:     func(*coremock.MockSearcher) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "negative limit",
			queryParams:    "?phrase=test&limit=-1",
			setupMocks:     func(*coremock.MockSearcher) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:        "invalid search query",
			queryParams: "?phrase=test&limit=10",
			setupMocks: func(searcher *coremock.MockSearcher) {
				searcher.EXPECT().Search(gomock.Any(), "test", 10).Return(nil, core.ErrInvalidSearchQuery)
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:        "search service error",
			queryParams: "?phrase=test&limit=10",
			setupMocks: func(searcher *coremock.MockSearcher) {
				searcher.EXPECT().Search(gomock.Any(), "test", 10).Return(nil, errors.New("service error"))
			},
			expectedStatus: http.StatusBadGateway,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockSearcher := coremock.NewMockSearcher(ctrl)
			tt.setupMocks(mockSearcher)

			handler := rest.NewSearchHandler(slog.Default(), mockSearcher)

			req := httptest.NewRequest(http.MethodGet, "/search"+tt.queryParams, nil)
			w := httptest.NewRecorder()

			handler(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.validateBody != nil {
				tt.validateBody(t, w)
			}
		})
	}
}

func TestNewIndexSearchHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		queryParams    string
		setupMocks     func(*coremock.MockSearcher)
		expectedStatus int
		validateBody   func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name:        "success",
			queryParams: "?phrase=test&limit=10",
			setupMocks: func(searcher *coremock.MockSearcher) {
				searcher.EXPECT().SearchIndex(gomock.Any(), "test", 10).Return([]core.Comics{
					{ID: 1, URL: "https://xkcd.com/1/"},
				}, nil)
			},
			expectedStatus: http.StatusOK,
			validateBody: func(t *testing.T, w *httptest.ResponseRecorder) {
				var body struct {
					Comics []struct {
						ID  int    `json:"id"`
						URL string `json:"url"`
					} `json:"comics"`
					Total int `json:"total"`
				}
				err := json.Unmarshal(w.Body.Bytes(), &body)
				require.NoError(t, err)
				assert.Equal(t, 1, body.Total)
			},
		},
		{
			name:           "empty phrase",
			queryParams:    "?phrase=",
			setupMocks:     func(*coremock.MockSearcher) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:        "invalid search query",
			queryParams: "?phrase=test&limit=10",
			setupMocks: func(searcher *coremock.MockSearcher) {
				searcher.EXPECT().SearchIndex(gomock.Any(), "test", 10).Return(nil, core.ErrInvalidSearchQuery)
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:        "search service error",
			queryParams: "?phrase=test&limit=10",
			setupMocks: func(searcher *coremock.MockSearcher) {
				searcher.EXPECT().SearchIndex(gomock.Any(), "test", 10).Return(nil, errors.New("service error"))
			},
			expectedStatus: http.StatusBadGateway,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockSearcher := coremock.NewMockSearcher(ctrl)
			tt.setupMocks(mockSearcher)

			handler := rest.NewIndexSearchHandler(slog.Default(), mockSearcher)

			req := httptest.NewRequest(http.MethodGet, "/search/index"+tt.queryParams, nil)
			w := httptest.NewRecorder()

			handler(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.validateBody != nil {
				tt.validateBody(t, w)
			}
		})
	}
}
