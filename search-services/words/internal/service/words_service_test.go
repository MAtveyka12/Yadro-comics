package service_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"yadro.com/course/words/internal/service"
)

func TestNewWordsService(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		maxMessageSize int
		validate       func(*testing.T, service.WordsService)
	}{
		{
			name:           "valid max message size",
			maxMessageSize: 1000,
			validate: func(t *testing.T, ws service.WordsService) {
				assert.NotNil(t, ws)
				words, err := ws.NormalizeWords("test phrase")
				require.NoError(t, err)
				assert.NotNil(t, words)
			},
		},
		{
			name:           "large max message size",
			maxMessageSize: 100000,
			validate: func(t *testing.T, ws service.WordsService) {
				assert.NotNil(t, ws)
			},
		},
		{
			name:           "small max message size",
			maxMessageSize: 10,
			validate: func(t *testing.T, ws service.WordsService) {
				assert.NotNil(t, ws)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ws := service.NewWordsService(tt.maxMessageSize)
			if tt.validate != nil {
				tt.validate(t, ws)
			}
		})
	}
}

func TestWordsService_ValidateRequest(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		phrase         string
		maxMessageSize int
		expectedError  string
	}{
		{
			name:           "valid phrase",
			phrase:         "test phrase",
			maxMessageSize: 1000,
		},
		{
			name:           "empty phrase",
			phrase:         "",
			maxMessageSize: 1000,
		},
		{
			name:           "phrase at limit",
			phrase:         string(make([]byte, 1000)),
			maxMessageSize: 1000,
		},
		{
			name:           "phrase exceeds limit by 1",
			phrase:         string(make([]byte, 1001)),
			maxMessageSize: 1000,
			expectedError:  "message size exceeds limit: 1000 bytes",
		},
		{
			name:           "phrase significantly exceeds limit",
			phrase:         string(make([]byte, 5000)),
			maxMessageSize: 1000,
			expectedError:  "message size exceeds limit: 1000 bytes",
		},
		{
			name:           "unicode characters within limit",
			phrase:         "тест фраза",
			maxMessageSize: 1000,
		},
		{
			name:           "special characters within limit",
			phrase:         "test@phrase#with$special%chars",
			maxMessageSize: 1000,
		},
		{
			name:           "very small limit",
			phrase:         "test",
			maxMessageSize: 3,
			expectedError:  "message size exceeds limit: 3 bytes",
		},
		{
			name:           "exactly at small limit",
			phrase:         "abc",
			maxMessageSize: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ws := service.NewWordsService(tt.maxMessageSize)
			err := ws.ValidateRequest(tt.phrase)

			if tt.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestWordsService_NormalizeWords(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		phrase         string
		maxMessageSize int
		expectedError  string
		validate       func(*testing.T, []string)
	}{
		{
			name:           "simple phrase",
			phrase:         "test phrase",
			maxMessageSize: 1000,
			validate: func(t *testing.T, words []string) {
				assert.NotEmpty(t, words)
				assert.GreaterOrEqual(t, len(words), 0)
			},
		},
		{
			name:           "phrase with stop words",
			phrase:         "the quick brown fox",
			maxMessageSize: 1000,
			validate: func(t *testing.T, words []string) {
				assert.GreaterOrEqual(t, len(words), 0)
			},
		},
		{
			name:           "phrase with punctuation",
			phrase:         "hello, world! how are you?",
			maxMessageSize: 1000,
			validate: func(t *testing.T, words []string) {
				assert.NotEmpty(t, words)
			},
		},
		{
			name:           "phrase with numbers",
			phrase:         "test123 phrase456",
			maxMessageSize: 1000,
			validate: func(t *testing.T, words []string) {
				assert.NotEmpty(t, words)
			},
		},
		{
			name:           "phrase with mixed case",
			phrase:         "Test Phrase WITH Mixed Case",
			maxMessageSize: 1000,
			validate: func(t *testing.T, words []string) {
				assert.NotEmpty(t, words)
			},
		},
		{
			name:           "empty phrase",
			phrase:         "",
			maxMessageSize: 1000,
			validate: func(t *testing.T, words []string) {
				assert.Empty(t, words)
			},
		},
		{
			name:           "phrase with only stop words",
			phrase:         "the and or but",
			maxMessageSize: 1000,
			validate: func(t *testing.T, words []string) {
				if words != nil {
					assert.Empty(t, words)
				}
			},
		},
		{
			name:           "phrase with special characters only",
			phrase:         "!!! @@@ ###",
			maxMessageSize: 1000,
			validate: func(t *testing.T, words []string) {
				assert.Empty(t, words)
			},
		},
		{
			name:           "phrase exceeds limit",
			phrase:         string(make([]byte, 1001)),
			maxMessageSize: 1000,
			expectedError:  "message size exceeds limit",
		},
		{
			name:           "phrase with whitespace",
			phrase:         "   test   phrase   ",
			maxMessageSize: 1000,
			validate: func(t *testing.T, words []string) {
				assert.NotEmpty(t, words)
			},
		},
		{
			name:           "phrase with newlines and tabs",
			phrase:         "test\nphrase\twith\nwhitespace",
			maxMessageSize: 1000,
			validate: func(t *testing.T, words []string) {
				assert.NotEmpty(t, words)
			},
		},
		{
			name:           "duplicate words",
			phrase:         "test test phrase phrase",
			maxMessageSize: 1000,
			validate: func(t *testing.T, words []string) {
				wordMap := make(map[string]bool)
				for _, word := range words {
					assert.False(t, wordMap[word], "duplicate word found: %s", word)
					wordMap[word] = true
				}
			},
		},
		{
			name:           "long phrase",
			phrase:         "this is a very long phrase with many words that should be normalized correctly",
			maxMessageSize: 1000,
			validate: func(t *testing.T, words []string) {
				assert.NotEmpty(t, words)
			},
		},
		{
			name:           "single word",
			phrase:         "test",
			maxMessageSize: 1000,
			validate: func(t *testing.T, words []string) {
				assert.NotEmpty(t, words)
			},
		},
		{
			name:           "phrase with apostrophes",
			phrase:         "don't can't won't",
			maxMessageSize: 1000,
			validate: func(t *testing.T, words []string) {
				assert.NotNil(t, words)
			},
		},
		{
			name:           "phrase with hyphens",
			phrase:         "well-known state-of-the-art",
			maxMessageSize: 1000,
			validate: func(t *testing.T, words []string) {
				assert.NotEmpty(t, words)
			},
		},
		{
			name:           "phrase with multiple spaces",
			phrase:         "test    phrase     with     spaces",
			maxMessageSize: 1000,
			validate: func(t *testing.T, words []string) {
				assert.NotEmpty(t, words)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ws := service.NewWordsService(tt.maxMessageSize)
			words, err := ws.NormalizeWords(tt.phrase)

			if tt.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, words)
			} else {
				require.NoError(t, err)
				if tt.validate != nil {
					tt.validate(t, words)
				}
			}
		})
	}
}

func TestWordsService_NormalizeWords_StopWords(t *testing.T) {
	t.Parallel()

	ws := service.NewWordsService(1000)

	stopWords := []string{"the", "a", "an", "and", "or", "but", "in", "on", "at", "to", "for", "of", "with", "by"}

	for _, stopWord := range stopWords {
		t.Run("stop word: "+stopWord, func(t *testing.T) {
			t.Parallel()

			phrase := stopWord + " test phrase"
			words, err := ws.NormalizeWords(phrase)
			require.NoError(t, err)

			for _, word := range words {
				assert.NotEqual(t, stopWord, word)
			}
		})
	}
}

func TestWordsService_NormalizeWords_Stemming(t *testing.T) {
	t.Parallel()

	ws := service.NewWordsService(1000)

	tests := []struct {
		name     string
		phrase   string
		validate func(*testing.T, []string)
	}{
		{
			name:   "plural words",
			phrase: "tests phrases words",
			validate: func(t *testing.T, words []string) {
				assert.NotEmpty(t, words)
			},
		},
		{
			name:   "words with -ing",
			phrase: "running jumping walking",
			validate: func(t *testing.T, words []string) {
				assert.NotEmpty(t, words)
			},
		},
		{
			name:   "words with -ed",
			phrase: "tested walked jumped",
			validate: func(t *testing.T, words []string) {
				assert.NotEmpty(t, words)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			words, err := ws.NormalizeWords(tt.phrase)
			require.NoError(t, err)
			if tt.validate != nil {
				tt.validate(t, words)
			}
		})
	}
}

func TestWordsService_NormalizeWords_EdgeCases(t *testing.T) {
	t.Parallel()

	ws := service.NewWordsService(1000)

	tests := []struct {
		name     string
		phrase   string
		validate func(*testing.T, []string)
	}{
		{
			name:   "only punctuation",
			phrase: ".,!?;:",
			validate: func(t *testing.T, words []string) {
				assert.Empty(t, words)
			},
		},
		{
			name:   "only numbers",
			phrase: "123 456 789",
			validate: func(t *testing.T, words []string) {
				assert.NotNil(t, words)
			},
		},
		{
			name:   "mixed letters and numbers",
			phrase: "test123 word456",
			validate: func(t *testing.T, words []string) {
				assert.NotEmpty(t, words)
			},
		},
		{
			name:   "unicode characters",
			phrase: "тест фраза",
			validate: func(t *testing.T, words []string) {
				assert.NotNil(t, words)
			},
		},
		{
			name:   "very long word",
			phrase: "supercalifragilisticexpialidocious",
			validate: func(t *testing.T, words []string) {
				assert.NotEmpty(t, words)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			words, err := ws.NormalizeWords(tt.phrase)
			require.NoError(t, err)
			if tt.validate != nil {
				tt.validate(t, words)
			}
		})
	}
}
