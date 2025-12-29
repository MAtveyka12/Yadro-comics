package core_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"yadro.com/course/update/core"
)

func TestServiceStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		status core.ServiceStatus
		valid  bool
	}{
		{
			name:   "StatusRunning",
			status: core.StatusRunning,
			valid:  true,
		},
		{
			name:   "StatusIdle",
			status: core.StatusIdle,
			valid:  true,
		},
		{
			name:   "empty status",
			status: "",
			valid:  false,
		},
		{
			name:   "invalid status",
			status: core.ServiceStatus("invalid"),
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

func TestDBStats(t *testing.T) {
	t.Parallel()

	t.Run("db stats creation", func(t *testing.T) {
		t.Parallel()

		stats := core.DBStats{
			WordsTotal:    100,
			WordsUnique:   50,
			ComicsFetched: 10,
		}

		assert.Equal(t, 100, stats.WordsTotal)
		assert.Equal(t, 50, stats.WordsUnique)
		assert.Equal(t, 10, stats.ComicsFetched)
	})
}

func TestServiceStats(t *testing.T) {
	t.Parallel()

	t.Run("service stats creation", func(t *testing.T) {
		t.Parallel()

		stats := core.ServiceStats{
			DBStats: core.DBStats{
				WordsTotal:    100,
				WordsUnique:   50,
				ComicsFetched: 10,
			},
			ComicsTotal: 200,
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
			ID:         1,
			URL:        "https://xkcd.com/1/",
			Title:      "Test Title",
			SafeTitle:  "Test Safe Title",
			Transcript: "Test transcript",
			Alt:        "Test alt",
			Words:      []string{"test", "word"},
		}

		assert.Equal(t, 1, comics.ID)
		assert.Equal(t, "https://xkcd.com/1/", comics.URL)
		assert.Equal(t, "Test Title", comics.Title)
		assert.Equal(t, "Test Safe Title", comics.SafeTitle)
		assert.Equal(t, "Test transcript", comics.Transcript)
		assert.Equal(t, "Test alt", comics.Alt)
		assert.Len(t, comics.Words, 2)
	})
}

func TestXKCDInfo(t *testing.T) {
	t.Parallel()

	t.Run("xkcd info creation", func(t *testing.T) {
		t.Parallel()

		info := core.XKCDInfo{
			ID:         1,
			URL:        "https://xkcd.com/1/",
			Title:      "Test Title",
			SafeTitle:  "Test Safe Title",
			Transcript: "Test transcript",
			Alt:        "Test alt",
		}

		assert.Equal(t, 1, info.ID)
		assert.Equal(t, "https://xkcd.com/1/", info.URL)
		assert.Equal(t, "Test Title", info.Title)
		assert.Equal(t, "Test Safe Title", info.SafeTitle)
		assert.Equal(t, "Test transcript", info.Transcript)
		assert.Equal(t, "Test alt", info.Alt)
	})
}

