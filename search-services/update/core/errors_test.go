package core_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"yadro.com/course/update/core"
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
			name:     "ErrNotFound",
			err:      core.ErrNotFound,
			expected: "resource is not found",
		},
		{
			name:     "ErrUpdateInProgress",
			err:      core.ErrUpdateInProgress,
			expected: "update is already in progress",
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

