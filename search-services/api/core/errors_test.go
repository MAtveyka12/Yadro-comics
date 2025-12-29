package core_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"yadro.com/course/api/core"
)

func TestErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		err      error
		expected string
	}{
		{
			name:     "ErrBadArguments",
			err:      core.ErrBadArguments,
			expected: "arguments are not acceptable",
		},
		{
			name:     "ErrAlreadyExists",
			err:      core.ErrAlreadyExists,
			expected: "resource or task already exists",
		},
		{
			name:     "ErrUpdateInProgress",
			err:      core.ErrUpdateInProgress,
			expected: "update is already in progress",
		},
		{
			name:     "ErrWordsUnavailable",
			err:      core.ErrWordsUnavailable,
			expected: "words service unavailable",
		},
		{
			name:     "ErrWordsOverloaded",
			err:      core.ErrWordsOverloaded,
			expected: "words service overloaded",
		},
		{
			name:     "ErrWordsInternal",
			err:      core.ErrWordsInternal,
			expected: "words internal error",
		},
		{
			name:     "ErrSearchUnavailable",
			err:      core.ErrSearchUnavailable,
			expected: "search service unavailable",
		},
		{
			name:     "ErrInvalidSearchQuery",
			err:      core.ErrInvalidSearchQuery,
			expected: "search query is invalid",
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

