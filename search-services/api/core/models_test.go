package core_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"yadro.com/course/api/core"
)

func TestUpdateStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		status core.UpdateStatus
		valid  bool
	}{
		{
			name:   "StatusUpdateUnknown",
			status: core.StatusUpdateUnknown,
			valid:  true,
		},
		{
			name:   "StatusUpdateIdle",
			status: core.StatusUpdateIdle,
			valid:  true,
		},
		{
			name:   "StatusUpdateRunning",
			status: core.StatusUpdateRunning,
			valid:  true,
		},
		{
			name:   "empty status",
			status: "",
			valid:  false,
		},
		{
			name:   "invalid status",
			status: core.UpdateStatus("invalid"),
			valid:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if tt.valid {
				assert.NotEmpty(t, string(tt.status))
			}
		})
	}
}

func TestUpdateStats(t *testing.T) {
	t.Parallel()

	t.Run("update stats creation", func(t *testing.T) {
		t.Parallel()

		stats := core.UpdateStats{
			WordsTotal:    100,
			WordsUnique:   50,
			ComicsFetched: 10,
			ComicsTotal:   200,
		}

		assert.Equal(t, 100, stats.WordsTotal)
		assert.Equal(t, 50, stats.WordsUnique)
		assert.Equal(t, 10, stats.ComicsFetched)
		assert.Equal(t, 200, stats.ComicsTotal)
	})
}

func TestComics(t *testing.T) {
	t.Parallel()

	t.Run("comics creation", func(t *testing.T) {
		t.Parallel()

		comics := core.Comics{
			ID:    1,
			URL:   "https://xkcd.com/1/",
			Score: 10,
		}

		assert.Equal(t, 1, comics.ID)
		assert.Equal(t, "https://xkcd.com/1/", comics.URL)
		assert.Equal(t, 10, comics.Score)
	})
}

