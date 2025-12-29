package core_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"yadro.com/course/search/core"
)

func TestErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		err      error
		expected string
	}{
		{
			name:     "ErrEmptyPhrase",
			err:      core.ErrEmptyPhrase,
			expected: "phrase must not be empty",
		},
		{
			name:     "ErrNoSearchTerms",
			err:      core.ErrNoSearchTerms,
			expected: "phrase does not contain searchable terms",
		},
		{
			name:     "ErrTooManyRequests",
			err:      core.ErrTooManyRequests,
			expected: "query limit exceeds maximum allowed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.NotNil(t, tt.err)
			assert.Equal(t, tt.expected, tt.err.Error())
			assert.True(t, errors.Is(tt.err, tt.err))
		})
	}
}

