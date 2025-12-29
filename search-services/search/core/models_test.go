package core_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"yadro.com/course/search/core"
)

func TestComic(t *testing.T) {
	t.Parallel()

	t.Run("comic creation", func(t *testing.T) {
		t.Parallel()

		comic := core.Comic{
			ID:  1,
			URL: "https://xkcd.com/1/",
		}

		assert.Equal(t, 1, comic.ID)
		assert.Equal(t, "https://xkcd.com/1/", comic.URL)
	})

	t.Run("comic with zero values", func(t *testing.T) {
		t.Parallel()

		comic := core.Comic{}

		assert.Equal(t, 0, comic.ID)
		assert.Equal(t, "", comic.URL)
	})
}

