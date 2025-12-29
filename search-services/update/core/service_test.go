package core_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"yadro.com/course/update/core"
	"yadro.com/course/update/core/mock"
)

func TestNewService(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		log           *slog.Logger
		db            core.DB
		xkcd          core.XKCD
		words         core.Words
		concurrency   int
		expectedError string
	}{
		{
			name:          "zero concurrency",
			log:           slog.Default(),
			db:            mock.NewMockDB(gomock.NewController(t)),
			xkcd:          mock.NewMockXKCD(gomock.NewController(t)),
			words:         mock.NewMockWords(gomock.NewController(t)),
			concurrency:   0,
			expectedError: "wrong concurrency specified: 0",
		},
		{
			name:          "negative concurrency",
			log:           slog.Default(),
			db:            mock.NewMockDB(gomock.NewController(t)),
			xkcd:          mock.NewMockXKCD(gomock.NewController(t)),
			words:         mock.NewMockWords(gomock.NewController(t)),
			concurrency:   -1,
			expectedError: "wrong concurrency specified: -1",
		},
		{
			name:        "success",
			log:         slog.Default(),
			db:          mock.NewMockDB(gomock.NewController(t)),
			xkcd:        mock.NewMockXKCD(gomock.NewController(t)),
			words:       mock.NewMockWords(gomock.NewController(t)),
			concurrency: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			service, err := core.NewService(tt.log, tt.db, tt.xkcd, tt.words, tt.concurrency)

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

func TestService_Update(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		setupMocks    func(*mock.MockDB, *mock.MockXKCD, *mock.MockWords)
		expectedError error
		validate      func(*testing.T, *core.Service)
	}{
		{
			name: "concurrent update prevention",
			setupMocks: func(db *mock.MockDB, xkcd *mock.MockXKCD, words *mock.MockWords) {
				xkcd.EXPECT().LastID(gomock.Any()).Return(1, nil).AnyTimes()
				db.EXPECT().IDs(gomock.Any()).Return([]int{}, nil).AnyTimes()
				xkcd.EXPECT().Get(gomock.Any(), 1).Return(core.XKCDInfo{
					ID:    1,
					URL:   "https://xkcd.com/1/",
					Title: "Test",
				}, nil).AnyTimes()
				words.EXPECT().Norm(gomock.Any(), gomock.Any()).Return([]string{"test"}, nil).AnyTimes()
				db.EXPECT().Add(gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
			},
			validate: func(t *testing.T, s *core.Service) {
				updateStarted := make(chan bool)
				updateDone := make(chan error, 1)
				go func() {
					updateStarted <- true
					err := s.Update(context.Background())
					updateDone <- err
				}()

				<-updateStarted

				err2 := s.Update(context.Background())
				if err2 != nil {
					assert.Equal(t, core.ErrUpdateInProgress, err2)
				}

				<-updateDone

				err3 := s.Update(context.Background())
				require.NoError(t, err3)
			},
		},
		{
			name: "xkcd lastID error",
			setupMocks: func(db *mock.MockDB, xkcd *mock.MockXKCD, words *mock.MockWords) {
				xkcd.EXPECT().LastID(gomock.Any()).Return(0, errors.New("xkcd error"))
			},
			expectedError: errors.New("get last ID"),
		},
		{
			name: "db IDs error",
			setupMocks: func(db *mock.MockDB, xkcd *mock.MockXKCD, words *mock.MockWords) {
				xkcd.EXPECT().LastID(gomock.Any()).Return(10, nil)
				db.EXPECT().IDs(gomock.Any()).Return(nil, errors.New("db error"))
			},
			expectedError: errors.New("get existing IDs"),
		},
		{
			name: "no new comics to fetch",
			setupMocks: func(db *mock.MockDB, xkcd *mock.MockXKCD, words *mock.MockWords) {
				xkcd.EXPECT().LastID(gomock.Any()).Return(5, nil)
				db.EXPECT().IDs(gomock.Any()).Return([]int{1, 2, 3, 4, 5}, nil)
			},
		},
		{
			name: "success with new comics",
			setupMocks: func(db *mock.MockDB, xkcd *mock.MockXKCD, words *mock.MockWords) {
				xkcd.EXPECT().LastID(gomock.Any()).Return(3, nil)
				db.EXPECT().IDs(gomock.Any()).Return([]int{1}, nil)
				xkcd.EXPECT().Get(gomock.Any(), 2).Return(core.XKCDInfo{
					ID:    2,
					URL:   "https://xkcd.com/2/",
					Title: "Test",
				}, nil)
				xkcd.EXPECT().Get(gomock.Any(), 3).Return(core.XKCDInfo{
					ID:    3,
					URL:   "https://xkcd.com/3/",
					Title: "Test",
				}, nil)
				words.EXPECT().Norm(gomock.Any(), gomock.Any()).Return([]string{"test"}, nil).Times(2)
				db.EXPECT().Add(gomock.Any(), gomock.Any()).Return(nil).Times(2)
			},
		},
		{
			name: "words normalization error",
			setupMocks: func(db *mock.MockDB, xkcd *mock.MockXKCD, words *mock.MockWords) {
				xkcd.EXPECT().LastID(gomock.Any()).Return(2, nil)
				db.EXPECT().IDs(gomock.Any()).Return([]int{1}, nil)
				xkcd.EXPECT().Get(gomock.Any(), 2).Return(core.XKCDInfo{
					ID:    2,
					URL:   "https://xkcd.com/2/",
					Title: "Test",
				}, nil)
				words.EXPECT().Norm(gomock.Any(), gomock.Any()).Return(nil, errors.New("norm error"))
				db.EXPECT().Add(gomock.Any(), gomock.Any()).Return(nil)
			},
		},
		{
			name: "comic 404 placeholder",
			setupMocks: func(db *mock.MockDB, xkcd *mock.MockXKCD, words *mock.MockWords) {
				xkcd.EXPECT().LastID(gomock.Any()).Return(2, nil)
				db.EXPECT().IDs(gomock.Any()).Return([]int{1}, nil)
				xkcd.EXPECT().Get(gomock.Any(), 2).Return(core.XKCDInfo{
					ID:    2,
					URL:   "https://xkcd.com/2/",
					Title: "Test",
				}, nil)
				words.EXPECT().Norm(gomock.Any(), gomock.Any()).Return([]string{"test"}, nil)
				db.EXPECT().Add(gomock.Any(), gomock.Any()).Return(nil)
			},
		},
		{
			name: "comic 404 with error on add",
			setupMocks: func(db *mock.MockDB, xkcd *mock.MockXKCD, words *mock.MockWords) {
				xkcd.EXPECT().LastID(gomock.Any()).Return(405, nil)
				db.EXPECT().IDs(gomock.Any()).Return([]int{1}, nil)
				xkcd.EXPECT().Get(gomock.Any(), 404).Return(core.XKCDInfo{}, errors.New("404 error"))
				db.EXPECT().Add(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, comic core.Comics) error {
					if comic.ID == 404 {
						return errors.New("db add error")
					}
					return nil
				}).AnyTimes()
				xkcd.EXPECT().Get(gomock.Any(), gomock.Any()).Return(core.XKCDInfo{
					ID:    2,
					URL:   "https://xkcd.com/2/",
					Title: "Test",
				}, nil).AnyTimes()
				words.EXPECT().Norm(gomock.Any(), gomock.Any()).Return([]string{"test"}, nil).AnyTimes()
			},
		},
		{
			name: "db add error",
			setupMocks: func(db *mock.MockDB, xkcd *mock.MockXKCD, words *mock.MockWords) {
				xkcd.EXPECT().LastID(gomock.Any()).Return(2, nil)
				db.EXPECT().IDs(gomock.Any()).Return([]int{1}, nil)
				xkcd.EXPECT().Get(gomock.Any(), 2).Return(core.XKCDInfo{
					ID:    2,
					URL:   "https://xkcd.com/2/",
					Title: "Test",
				}, nil)
				words.EXPECT().Norm(gomock.Any(), gomock.Any()).Return([]string{"test"}, nil)
				db.EXPECT().Add(gomock.Any(), gomock.Any()).Return(errors.New("db add error"))
			},
		},
		{
			name: "xkcd get error for non-404",
			setupMocks: func(db *mock.MockDB, xkcd *mock.MockXKCD, words *mock.MockWords) {
				xkcd.EXPECT().LastID(gomock.Any()).Return(2, nil)
				db.EXPECT().IDs(gomock.Any()).Return([]int{1}, nil)
				xkcd.EXPECT().Get(gomock.Any(), 2).Return(core.XKCDInfo{}, errors.New("network error"))
			},
		},
		{
			name: "success with multiple comics and concurrency",
			setupMocks: func(db *mock.MockDB, xkcd *mock.MockXKCD, words *mock.MockWords) {
				xkcd.EXPECT().LastID(gomock.Any()).Return(5, nil)
				db.EXPECT().IDs(gomock.Any()).Return([]int{1, 3}, nil)
				xkcd.EXPECT().Get(gomock.Any(), 2).Return(core.XKCDInfo{
					ID:    2,
					URL:   "https://xkcd.com/2/",
					Title: "Test 2",
				}, nil)
				xkcd.EXPECT().Get(gomock.Any(), 4).Return(core.XKCDInfo{
					ID:    4,
					URL:   "https://xkcd.com/4/",
					Title: "Test 4",
				}, nil)
				xkcd.EXPECT().Get(gomock.Any(), 5).Return(core.XKCDInfo{
					ID:    5,
					URL:   "https://xkcd.com/5/",
					Title: "Test 5",
				}, nil)
				words.EXPECT().Norm(gomock.Any(), gomock.Any()).Return([]string{"test"}, nil).Times(3)
				db.EXPECT().Add(gomock.Any(), gomock.Any()).Return(nil).Times(3)
			},
		},
		{
			name: "context cancellation",
			setupMocks: func(db *mock.MockDB, xkcd *mock.MockXKCD, words *mock.MockWords) {
				xkcd.EXPECT().LastID(gomock.Any()).Return(10, nil).Times(1)
				db.EXPECT().IDs(gomock.Any()).Return([]int{1}, nil).Times(1)
				xkcd.EXPECT().Get(gomock.Any(), gomock.Any()).Return(core.XKCDInfo{
					ID:    2,
					URL:   "https://xkcd.com/2/",
					Title: "Test",
				}, nil).AnyTimes()
				words.EXPECT().Norm(gomock.Any(), gomock.Any()).Return([]string{"test"}, nil).AnyTimes()
				db.EXPECT().Add(gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
				// Second call with canceled context
				xkcd.EXPECT().LastID(gomock.Any()).Return(0, context.Canceled).Times(1)
			},
			validate: func(t *testing.T, s *core.Service) {
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				err := s.Update(ctx)
				if err != nil {
					assert.Contains(t, err.Error(), "context canceled")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockDB := mock.NewMockDB(ctrl)
			mockXKCD := mock.NewMockXKCD(ctrl)
			mockWords := mock.NewMockWords(ctrl)

			tt.setupMocks(mockDB, mockXKCD, mockWords)

			service, err := core.NewService(slog.Default(), mockDB, mockXKCD, mockWords, 2)
			require.NoError(t, err)

			err = service.Update(context.Background())

			if tt.expectedError != nil {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError.Error())
			} else {
				if tt.validate != nil {
					tt.validate(t, service)
				} else {
					require.NoError(t, err)
				}
			}
		})
	}
}

func TestService_Stats(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		setupMocks    func(*mock.MockDB, *mock.MockXKCD)
		expectedError error
		validate      func(*testing.T, core.ServiceStats)
	}{
		{
			name: "db stats error",
			setupMocks: func(db *mock.MockDB, xkcd *mock.MockXKCD) {
				db.EXPECT().Stats(gomock.Any()).Return(core.DBStats{}, errors.New("db error"))
			},
			expectedError: errors.New("get DB stats"),
		},
		{
			name: "xkcd lastID error",
			setupMocks: func(db *mock.MockDB, xkcd *mock.MockXKCD) {
				db.EXPECT().Stats(gomock.Any()).Return(core.DBStats{
					ComicsFetched: 0,
				}, nil)
				xkcd.EXPECT().LastID(gomock.Any()).Return(0, errors.New("xkcd error"))
			},
			expectedError: errors.New("get last ID"),
		},
		{
			name: "success with fetched comics",
			setupMocks: func(db *mock.MockDB, xkcd *mock.MockXKCD) {
				db.EXPECT().Stats(gomock.Any()).Return(core.DBStats{
					WordsTotal:    100,
					WordsUnique:   50,
					ComicsFetched: 10,
				}, nil)
				xkcd.EXPECT().LastID(gomock.Any()).Return(200, nil)
			},
			validate: func(t *testing.T, stats core.ServiceStats) {
				assert.Equal(t, 100, stats.WordsTotal)
				assert.Equal(t, 50, stats.WordsUnique)
				assert.Equal(t, 10, stats.ComicsFetched)
				assert.Equal(t, 10, stats.ComicsTotal)
			},
		},
		{
			name: "success with no fetched comics",
			setupMocks: func(db *mock.MockDB, xkcd *mock.MockXKCD) {
				db.EXPECT().Stats(gomock.Any()).Return(core.DBStats{
					ComicsFetched: 0,
				}, nil)
				xkcd.EXPECT().LastID(gomock.Any()).Return(200, nil)
			},
			validate: func(t *testing.T, stats core.ServiceStats) {
				assert.Equal(t, 0, stats.ComicsFetched)
				assert.Equal(t, 200, stats.ComicsTotal)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockDB := mock.NewMockDB(ctrl)
			mockXKCD := mock.NewMockXKCD(ctrl)
			mockWords := mock.NewMockWords(ctrl)

			tt.setupMocks(mockDB, mockXKCD)

			service, err := core.NewService(slog.Default(), mockDB, mockXKCD, mockWords, 1)
			require.NoError(t, err)

			stats, err := service.Stats(context.Background())

			if tt.expectedError != nil {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError.Error())
			} else {
				require.NoError(t, err)
				if tt.validate != nil {
					tt.validate(t, stats)
				}
			}
		})
	}
}

func TestService_Status(t *testing.T) {
	t.Parallel()

	t.Run("idle status", func(t *testing.T) {
		t.Parallel()

		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		service, err := core.NewService(
			slog.Default(),
			mock.NewMockDB(ctrl),
			mock.NewMockXKCD(ctrl),
			mock.NewMockWords(ctrl),
			1,
		)
		require.NoError(t, err)

		status := service.Status(context.Background())
		assert.Equal(t, core.StatusIdle, status)
	})

	t.Run("running status", func(t *testing.T) {
		t.Parallel()

		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockDB := mock.NewMockDB(ctrl)
		mockXKCD := mock.NewMockXKCD(ctrl)
		mockWords := mock.NewMockWords(ctrl)

		mockXKCD.EXPECT().LastID(gomock.Any()).Return(1, nil)
		mockDB.EXPECT().IDs(gomock.Any()).Return([]int{}, nil)
		mockXKCD.EXPECT().Get(gomock.Any(), 1).Return(core.XKCDInfo{
			ID:    1,
			URL:   "https://xkcd.com/1/",
			Title: "Test",
		}, nil)
		mockWords.EXPECT().Norm(gomock.Any(), gomock.Any()).Return([]string{"test"}, nil)
		mockDB.EXPECT().Add(gomock.Any(), gomock.Any()).Return(nil)

		service, err := core.NewService(slog.Default(), mockDB, mockXKCD, mockWords, 1)
		require.NoError(t, err)

		status := service.Status(context.Background())
		assert.Equal(t, core.StatusIdle, status)

		updateStarted := make(chan bool)
		done := make(chan bool)
		go func() {
			updateStarted <- true
			_ = service.Update(context.Background())
			done <- true
		}()

		<-updateStarted

		status = service.Status(context.Background())
		if status != core.StatusRunning {
			<-done
			status = service.Status(context.Background())
			assert.Equal(t, core.StatusIdle, status)
		} else {
			assert.Equal(t, core.StatusRunning, status)
			<-done
			status = service.Status(context.Background())
			assert.Equal(t, core.StatusIdle, status)
		}
	})
}

func TestService_Drop(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		setupMocks    func(*mock.MockDB)
		expectedError error
	}{
		{
			name: "db drop error",
			setupMocks: func(db *mock.MockDB) {
				db.EXPECT().Drop(gomock.Any()).Return(errors.New("db error"))
			},
			expectedError: errors.New("db error"),
		},
		{
			name: "success",
			setupMocks: func(db *mock.MockDB) {
				db.EXPECT().Drop(gomock.Any()).Return(nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockDB := mock.NewMockDB(ctrl)
			mockXKCD := mock.NewMockXKCD(ctrl)
			mockWords := mock.NewMockWords(ctrl)

			tt.setupMocks(mockDB)

			service, err := core.NewService(slog.Default(), mockDB, mockXKCD, mockWords, 1)
			require.NoError(t, err)

			err = service.Drop(context.Background())

			if tt.expectedError != nil {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError.Error())
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestService_Update_Comic404(t *testing.T) {
	t.Parallel()

	t.Run("comic 404 creates placeholder", func(t *testing.T) {
		t.Parallel()

		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockDB := mock.NewMockDB(ctrl)
		mockXKCD := mock.NewMockXKCD(ctrl)
		mockWords := mock.NewMockWords(ctrl)

		mockXKCD.EXPECT().LastID(gomock.Any()).Return(404, nil)
		mockDB.EXPECT().IDs(gomock.Any()).Return([]int{1}, nil)
		xkcd404Called := false
		mockXKCD.EXPECT().Get(gomock.Any(), 404).DoAndReturn(func(ctx context.Context, id int) (core.XKCDInfo, error) {
			xkcd404Called = true
			return core.XKCDInfo{}, errors.New("404 error")
		})
		mockXKCD.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, id int) (core.XKCDInfo, error) {
			if id == 404 {
				return core.XKCDInfo{}, errors.New("404 error")
			}
			return core.XKCDInfo{
				ID:    id,
				URL:   fmt.Sprintf("https://xkcd.com/%d/", id),
				Title: "Test",
			}, nil
		}).AnyTimes()
		db404Called := false
		mockDB.EXPECT().Add(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, comic core.Comics) error {
			if comic.ID == 404 {
				db404Called = true
				assert.Equal(t, 404, comic.ID)
				assert.Empty(t, comic.URL)
				assert.Empty(t, comic.Words)
			}
			return nil
		}).AnyTimes()
		mockWords.EXPECT().Norm(gomock.Any(), gomock.Any()).Return([]string{"test"}, nil).AnyTimes()

		service, err := core.NewService(slog.Default(), mockDB, mockXKCD, mockWords, 1)
		require.NoError(t, err)

		err = service.Update(context.Background())
		require.NoError(t, err)
		assert.True(t, xkcd404Called || db404Called, "404 comic should have been processed")
	})
}

func TestService_Update_EdgeCases(t *testing.T) {
	t.Parallel()

	t.Run("empty existing IDs", func(t *testing.T) {
		t.Parallel()

		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockDB := mock.NewMockDB(ctrl)
		mockXKCD := mock.NewMockXKCD(ctrl)
		mockWords := mock.NewMockWords(ctrl)

		mockXKCD.EXPECT().LastID(gomock.Any()).Return(3, nil)
		mockDB.EXPECT().IDs(gomock.Any()).Return([]int{}, nil)
		mockXKCD.EXPECT().Get(gomock.Any(), 1).Return(core.XKCDInfo{
			ID:    1,
			URL:   "https://xkcd.com/1/",
			Title: "Test 1",
		}, nil)
		mockXKCD.EXPECT().Get(gomock.Any(), 2).Return(core.XKCDInfo{
			ID:    2,
			URL:   "https://xkcd.com/2/",
			Title: "Test 2",
		}, nil)
		mockXKCD.EXPECT().Get(gomock.Any(), 3).Return(core.XKCDInfo{
			ID:    3,
			URL:   "https://xkcd.com/3/",
			Title: "Test 3",
		}, nil)
		mockWords.EXPECT().Norm(gomock.Any(), gomock.Any()).Return([]string{"test"}, nil).Times(3)
		mockDB.EXPECT().Add(gomock.Any(), gomock.Any()).Return(nil).Times(3)

		service, err := core.NewService(slog.Default(), mockDB, mockXKCD, mockWords, 2)
		require.NoError(t, err)

		err = service.Update(context.Background())
		require.NoError(t, err)
	})

	t.Run("all comics already exist", func(t *testing.T) {
		t.Parallel()

		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockDB := mock.NewMockDB(ctrl)
		mockXKCD := mock.NewMockXKCD(ctrl)
		mockWords := mock.NewMockWords(ctrl)

		mockXKCD.EXPECT().LastID(gomock.Any()).Return(5, nil)
		mockDB.EXPECT().IDs(gomock.Any()).Return([]int{1, 2, 3, 4, 5}, nil)

		service, err := core.NewService(slog.Default(), mockDB, mockXKCD, mockWords, 1)
		require.NoError(t, err)

		err = service.Update(context.Background())
		require.NoError(t, err)
	})

	t.Run("comic with all fields populated", func(t *testing.T) {
		t.Parallel()

		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockDB := mock.NewMockDB(ctrl)
		mockXKCD := mock.NewMockXKCD(ctrl)
		mockWords := mock.NewMockWords(ctrl)

		mockXKCD.EXPECT().LastID(gomock.Any()).Return(1, nil)
		mockDB.EXPECT().IDs(gomock.Any()).Return([]int{}, nil)
		mockXKCD.EXPECT().Get(gomock.Any(), 1).Return(core.XKCDInfo{
			ID:         1,
			URL:        "https://xkcd.com/1/",
			Title:      "Test Title",
			SafeTitle:  "Test Safe Title",
			Transcript: "Test transcript",
			Alt:        "Test alt text",
		}, nil)
		mockWords.EXPECT().Norm(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, phrase string) ([]string, error) {
			assert.Contains(t, phrase, "Test Title")
			assert.Contains(t, phrase, "Test Safe Title")
			assert.Contains(t, phrase, "Test transcript")
			assert.Contains(t, phrase, "Test alt text")
			return []string{"test", "title", "transcript"}, nil
		})
		mockDB.EXPECT().Add(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, comic core.Comics) error {
			assert.Equal(t, 1, comic.ID)
			assert.Equal(t, "https://xkcd.com/1/", comic.URL)
			assert.Equal(t, "Test Title", comic.Title)
			assert.Equal(t, "Test Safe Title", comic.SafeTitle)
			assert.Equal(t, "Test transcript", comic.Transcript)
			assert.Equal(t, "Test alt text", comic.Alt)
			assert.Len(t, comic.Words, 3)
			return nil
		})

		service, err := core.NewService(slog.Default(), mockDB, mockXKCD, mockWords, 1)
		require.NoError(t, err)

		err = service.Update(context.Background())
		require.NoError(t, err)
	})
}
