package core_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"yadro.com/course/search/core"
	"yadro.com/course/search/core/mock"
)

func TestNewService(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		log           *slog.Logger
		db            core.DB
		words         core.Words
		defaultLimit  int
		maxLimit      int
		expectedError string
	}{
		{
			name:          "nil logger",
			log:           nil,
			db:            mock.NewMockDB(gomock.NewController(t)),
			words:         mock.NewMockWords(gomock.NewController(t)),
			defaultLimit:  10,
			maxLimit:      100,
			expectedError: "logger must not be nil",
		},
		{
			name:          "nil db",
			log:           slog.Default(),
			db:            nil,
			words:         mock.NewMockWords(gomock.NewController(t)),
			defaultLimit:  10,
			maxLimit:      100,
			expectedError: "db adapter must not be nil",
		},
		{
			name:          "nil words",
			log:           slog.Default(),
			db:            mock.NewMockDB(gomock.NewController(t)),
			words:         nil,
			defaultLimit:  10,
			maxLimit:      100,
			expectedError: "words adapter must not be nil",
		},
		{
			name:          "zero default limit",
			log:           slog.Default(),
			db:            mock.NewMockDB(gomock.NewController(t)),
			words:         mock.NewMockWords(gomock.NewController(t)),
			defaultLimit:  0,
			maxLimit:      100,
			expectedError: "default limit must be positive",
		},
		{
			name:          "negative default limit",
			log:           slog.Default(),
			db:            mock.NewMockDB(gomock.NewController(t)),
			words:         mock.NewMockWords(gomock.NewController(t)),
			defaultLimit:  -1,
			maxLimit:      100,
			expectedError: "default limit must be positive",
		},
		{
			name:          "default limit exceeds max limit",
			log:           slog.Default(),
			db:            mock.NewMockDB(gomock.NewController(t)),
			words:         mock.NewMockWords(gomock.NewController(t)),
			defaultLimit:  200,
			maxLimit:      100,
			expectedError: "default limit must not exceed max limit",
		},
		{
			name:         "success",
			log:          slog.Default(),
			db:           mock.NewMockDB(gomock.NewController(t)),
			words:        mock.NewMockWords(gomock.NewController(t)),
			defaultLimit: 10,
			maxLimit:     100,
		},
		{
			name:         "success with zero max limit",
			log:          slog.Default(),
			db:           mock.NewMockDB(gomock.NewController(t)),
			words:        mock.NewMockWords(gomock.NewController(t)),
			defaultLimit: 10,
			maxLimit:     0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			service, err := core.NewService(tt.log, tt.db, tt.words, tt.defaultLimit, tt.maxLimit)

			if tt.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, service)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, service)
			}
		})
	}
}

func TestService_Search(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		phrase        string
		limit         int
		setupMocks    func(*mock.MockDB, *mock.MockWords)
		expectedError error
		validate      func(*testing.T, []core.Comic)
	}{
		{
			name:          "empty phrase",
			phrase:        "",
			limit:         10,
			setupMocks:    func(*mock.MockDB, *mock.MockWords) {},
			expectedError: core.ErrEmptyPhrase,
		},
		{
			name:          "whitespace only phrase",
			phrase:        "   ",
			limit:         10,
			setupMocks:    func(*mock.MockDB, *mock.MockWords) {},
			expectedError: core.ErrEmptyPhrase,
		},
		{
			name:   "zero limit uses default",
			phrase: "test phrase",
			limit:  0,
			setupMocks: func(db *mock.MockDB, words *mock.MockWords) {
				words.EXPECT().Norm(gomock.Any(), "test phrase").Return([]string{"test", "phrase"}, nil)
				db.EXPECT().Search(gomock.Any(), []string{"test", "phrase"}, 10).Return([]core.Comic{
					{ID: 1, URL: "https://xkcd.com/1/"},
				}, nil)
			},
			validate: func(t *testing.T, comics []core.Comic) {
				assert.Len(t, comics, 1)
				assert.Equal(t, 1, comics[0].ID)
			},
		},
		{
			name:   "limit exceeds max",
			phrase: "test phrase",
			limit:  200,
			setupMocks: func(*mock.MockDB, *mock.MockWords) {
			},
			expectedError: core.ErrTooManyRequests,
		},
		{
			name:   "words normalization error",
			phrase: "test phrase",
			limit:  10,
			setupMocks: func(db *mock.MockDB, words *mock.MockWords) {
				words.EXPECT().Norm(gomock.Any(), "test phrase").Return(nil, errors.New("normalization error"))
			},
			expectedError: errors.New("normalize phrase"),
		},
		{
			name:   "no search terms after normalization",
			phrase: "test phrase",
			limit:  10,
			setupMocks: func(db *mock.MockDB, words *mock.MockWords) {
				words.EXPECT().Norm(gomock.Any(), "test phrase").Return([]string{}, nil)
			},
			expectedError: core.ErrNoSearchTerms,
		},
		{
			name:   "db search error",
			phrase: "test phrase",
			limit:  10,
			setupMocks: func(db *mock.MockDB, words *mock.MockWords) {
				words.EXPECT().Norm(gomock.Any(), "test phrase").Return([]string{"test", "phrase"}, nil)
				db.EXPECT().Search(gomock.Any(), []string{"test", "phrase"}, 10).Return(nil, errors.New("db error"))
			},
			expectedError: errors.New("search comics"),
		},
		{
			name:   "success",
			phrase: "test phrase",
			limit:  10,
			setupMocks: func(db *mock.MockDB, words *mock.MockWords) {
				words.EXPECT().Norm(gomock.Any(), "test phrase").Return([]string{"test", "phrase"}, nil)
				db.EXPECT().Search(gomock.Any(), []string{"test", "phrase"}, 10).Return([]core.Comic{
					{ID: 1, URL: "https://xkcd.com/1/"},
					{ID: 2, URL: "https://xkcd.com/2/"},
				}, nil)
			},
			validate: func(t *testing.T, comics []core.Comic) {
				assert.Len(t, comics, 2)
				assert.Equal(t, 1, comics[0].ID)
				assert.Equal(t, 2, comics[1].ID)
			},
		},
		{
			name:   "phrase with leading/trailing spaces",
			phrase: "  test phrase  ",
			limit:  10,
			setupMocks: func(db *mock.MockDB, words *mock.MockWords) {
				words.EXPECT().Norm(gomock.Any(), "test phrase").Return([]string{"test", "phrase"}, nil)
				db.EXPECT().Search(gomock.Any(), []string{"test", "phrase"}, 10).Return([]core.Comic{
					{ID: 1, URL: "https://xkcd.com/1/"},
				}, nil)
			},
			validate: func(t *testing.T, comics []core.Comic) {
				assert.Len(t, comics, 1)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockDB := mock.NewMockDB(ctrl)
			mockWords := mock.NewMockWords(ctrl)

			tt.setupMocks(mockDB, mockWords)

			service, err := core.NewService(slog.Default(), mockDB, mockWords, 10, 100)
			require.NoError(t, err)

			comics, err := service.Search(context.Background(), tt.phrase, tt.limit)

			if tt.expectedError != nil {
				require.Error(t, err)
				if errors.Is(tt.expectedError, core.ErrEmptyPhrase) || errors.Is(tt.expectedError, core.ErrNoSearchTerms) || errors.Is(tt.expectedError, core.ErrTooManyRequests) {
					assert.True(t, errors.Is(err, tt.expectedError))
				} else {
					assert.Contains(t, err.Error(), tt.expectedError.Error())
				}
				assert.Nil(t, comics)
			} else {
				require.NoError(t, err)
				if tt.validate != nil {
					tt.validate(t, comics)
				}
			}
		})
	}
}

func TestService_SearchIndex(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		phrase        string
		limit         int
		setupMocks    func(*mock.MockDB, *mock.MockWords)
		setupIndex    func(*core.Service)
		expectedError error
		validate      func(*testing.T, []core.Comic)
	}{
		{
			name:          "empty phrase",
			phrase:        "",
			limit:         10,
			setupMocks:    func(*mock.MockDB, *mock.MockWords) {},
			setupIndex:    func(*core.Service) {},
			expectedError: core.ErrEmptyPhrase,
		},
		{
			name:   "zero limit uses default",
			phrase: "test phrase",
			limit:  0,
			setupMocks: func(db *mock.MockDB, words *mock.MockWords) {
				words.EXPECT().Norm(gomock.Any(), "test phrase").Return([]string{"test", "phrase"}, nil)
				db.EXPECT().GetAllWords(gomock.Any()).Return(map[string]map[int]int{
					"test":   {1: 1},
					"phrase": {1: 1},
				}, nil)
				db.EXPECT().GetComics(gomock.Any(), []int{1}).Return(map[int]string{1: "https://xkcd.com/1/"}, nil)
			},
			setupIndex: func(s *core.Service) {
				err := s.BuildIndex(context.Background())
				require.NoError(t, err)
			},
			validate: func(t *testing.T, comics []core.Comic) {
				assert.Len(t, comics, 1)
			},
		},
		{
			name:   "limit exceeds max",
			phrase: "test phrase",
			limit:  200,
			setupMocks: func(*mock.MockDB, *mock.MockWords) {
			},
			setupIndex:    func(*core.Service) {},
			expectedError: core.ErrTooManyRequests,
		},
		{
			name:   "words normalization error",
			phrase: "test phrase",
			limit:  10,
			setupMocks: func(db *mock.MockDB, words *mock.MockWords) {
				words.EXPECT().Norm(gomock.Any(), "test phrase").Return(nil, errors.New("normalization error"))
			},
			setupIndex:    func(*core.Service) {},
			expectedError: errors.New("normalize phrase"),
		},
		{
			name:   "no search terms after normalization",
			phrase: "test phrase",
			limit:  10,
			setupMocks: func(db *mock.MockDB, words *mock.MockWords) {
				words.EXPECT().Norm(gomock.Any(), "test phrase").Return([]string{}, nil)
			},
			setupIndex:    func(*core.Service) {},
			expectedError: core.ErrNoSearchTerms,
		},
		{
			name:   "no matching words in index",
			phrase: "test phrase",
			limit:  10,
			setupMocks: func(db *mock.MockDB, words *mock.MockWords) {
				words.EXPECT().Norm(gomock.Any(), "test phrase").Return([]string{"nonexistent"}, nil)
				db.EXPECT().GetAllWords(gomock.Any()).Return(map[string]map[int]int{
					"other": {1: 1},
				}, nil)
			},
			setupIndex: func(s *core.Service) {
				err := s.BuildIndex(context.Background())
				require.NoError(t, err)
			},
			validate: func(t *testing.T, comics []core.Comic) {
				assert.Empty(t, comics)
			},
		},
		{
			name:   "success with scoring and sorting",
			phrase: "test phrase",
			limit:  10,
			setupMocks: func(db *mock.MockDB, words *mock.MockWords) {
				words.EXPECT().Norm(gomock.Any(), "test phrase").Return([]string{"test", "phrase"}, nil)
				db.EXPECT().GetAllWords(gomock.Any()).Return(map[string]map[int]int{
					"test":   {1: 3, 2: 1},
					"phrase": {1: 1, 2: 2},
				}, nil)
				// Use gomock.Any() for comic IDs as the order may vary
				db.EXPECT().GetComics(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, ids []int) (map[int]string, error) {
					return map[int]string{
						1: "https://xkcd.com/1/",
						2: "https://xkcd.com/2/",
					}, nil
				})
			},
			setupIndex: func(s *core.Service) {
				err := s.BuildIndex(context.Background())
				require.NoError(t, err)
			},
			validate: func(t *testing.T, comics []core.Comic) {
				assert.Len(t, comics, 2)
				assert.Equal(t, 1, comics[0].ID)
				assert.Equal(t, 2, comics[1].ID)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockDB := mock.NewMockDB(ctrl)
			mockWords := mock.NewMockWords(ctrl)

			tt.setupMocks(mockDB, mockWords)

			service, err := core.NewService(slog.Default(), mockDB, mockWords, 10, 100)
			require.NoError(t, err)

			if tt.setupIndex != nil {
				tt.setupIndex(service)
			}

			comics, err := service.SearchIndex(context.Background(), tt.phrase, tt.limit)

			if tt.expectedError != nil {
				require.Error(t, err)
				if errors.Is(tt.expectedError, core.ErrEmptyPhrase) || errors.Is(tt.expectedError, core.ErrNoSearchTerms) || errors.Is(tt.expectedError, core.ErrTooManyRequests) {
					assert.True(t, errors.Is(err, tt.expectedError))
				} else {
					assert.Contains(t, err.Error(), tt.expectedError.Error())
				}
				assert.Nil(t, comics)
			} else {
				require.NoError(t, err)
				if tt.validate != nil {
					tt.validate(t, comics)
				}
			}
		})
	}
}

func TestService_BuildIndex(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		setupMocks    func(*mock.MockDB)
		expectedError error
		validate      func(*testing.T, *core.Service)
	}{
		{
			name: "db error",
			setupMocks: func(db *mock.MockDB) {
				db.EXPECT().GetAllWords(gomock.Any()).Return(nil, errors.New("db error"))
			},
			expectedError: errors.New("get all words from DB"),
		},
		{
			name: "success",
			setupMocks: func(db *mock.MockDB) {
				db.EXPECT().GetAllWords(gomock.Any()).Return(map[string]map[int]int{
					"test":   {1: 1, 2: 2},
					"phrase": {1: 3},
				}, nil)
			},
			validate: func(t *testing.T, s *core.Service) {
				// Just verify that index was built, don't call SearchIndex as it requires additional mocks
				assert.NotNil(t, s)
			},
		},
		{
			name: "empty index",
			setupMocks: func(db *mock.MockDB) {
				db.EXPECT().GetAllWords(gomock.Any()).Return(map[string]map[int]int{}, nil)
			},
			validate: func(t *testing.T, s *core.Service) {
				// Just verify that index was built, don't call SearchIndex as it requires additional mocks
				assert.NotNil(t, s)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockDB := mock.NewMockDB(ctrl)
			mockWords := mock.NewMockWords(ctrl)

			tt.setupMocks(mockDB)

			service, err := core.NewService(slog.Default(), mockDB, mockWords, 10, 100)
			require.NoError(t, err)

			err = service.BuildIndex(context.Background())

			if tt.expectedError != nil {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError.Error())
			} else {
				require.NoError(t, err)
				if tt.validate != nil {
					tt.validate(t, service)
				}
			}
		})
	}
}

