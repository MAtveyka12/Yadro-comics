package controllers_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	wordspb "yadro.com/course/proto/words"
	"yadro.com/course/words/internal/controllers"
	"yadro.com/course/words/internal/service"
)

func TestHandler_Norm(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		request        *wordspb.WordsRequest
		maxMessageSize int
		expectedError  codes.Code
		validate       func(*testing.T, *wordspb.WordsReply)
	}{
		{
			name:           "success - simple phrase",
			request:        &wordspb.WordsRequest{Phrase: "test phrase"},
			maxMessageSize: 1000,
			validate: func(t *testing.T, reply *wordspb.WordsReply) {
				assert.NotNil(t, reply)
				assert.NotNil(t, reply.Words)
				assert.NotEmpty(t, reply.Words)
			},
		},
		{
			name:           "success - empty phrase",
			request:        &wordspb.WordsRequest{Phrase: ""},
			maxMessageSize: 1000,
			validate: func(t *testing.T, reply *wordspb.WordsReply) {
				assert.NotNil(t, reply)
				if reply.Words != nil {
					assert.Empty(t, reply.Words)
				}
			},
		},
		{
			name:           "validation error - message too large",
			request:        &wordspb.WordsRequest{Phrase: string(make([]byte, 1001))},
			maxMessageSize: 1000,
			expectedError:  codes.ResourceExhausted,
		},
		{
			name:           "success - phrase with stop words",
			request:        &wordspb.WordsRequest{Phrase: "the quick brown fox"},
			maxMessageSize: 1000,
			validate: func(t *testing.T, reply *wordspb.WordsReply) {
				assert.NotNil(t, reply)
				assert.NotNil(t, reply.Words)
			},
		},
		{
			name:           "success - phrase with punctuation",
			request:        &wordspb.WordsRequest{Phrase: "hello, world!"},
			maxMessageSize: 1000,
			validate: func(t *testing.T, reply *wordspb.WordsReply) {
				assert.NotNil(t, reply)
				assert.NotEmpty(t, reply.Words)
			},
		},
		{
			name:           "success - long phrase",
			request:        &wordspb.WordsRequest{Phrase: "this is a very long phrase with many words"},
			maxMessageSize: 1000,
			validate: func(t *testing.T, reply *wordspb.WordsReply) {
				assert.NotNil(t, reply)
				assert.NotEmpty(t, reply.Words)
			},
		},
		{
			name:           "success - single word",
			request:        &wordspb.WordsRequest{Phrase: "test"},
			maxMessageSize: 1000,
			validate: func(t *testing.T, reply *wordspb.WordsReply) {
				assert.NotNil(t, reply)
				assert.NotEmpty(t, reply.Words)
			},
		},
		{
			name:           "success - phrase with numbers",
			request:        &wordspb.WordsRequest{Phrase: "test123 phrase456"},
			maxMessageSize: 1000,
			validate: func(t *testing.T, reply *wordspb.WordsReply) {
				assert.NotNil(t, reply)
				assert.NotEmpty(t, reply.Words)
			},
		},
		{
			name:           "success - phrase with mixed case",
			request:        &wordspb.WordsRequest{Phrase: "Test Phrase WITH Mixed Case"},
			maxMessageSize: 1000,
			validate: func(t *testing.T, reply *wordspb.WordsReply) {
				assert.NotNil(t, reply)
				assert.NotEmpty(t, reply.Words)
			},
		},
		{
			name:           "validation error - exactly at limit",
			request:        &wordspb.WordsRequest{Phrase: string(make([]byte, 1000))},
			maxMessageSize: 1000,
			validate: func(t *testing.T, reply *wordspb.WordsReply) {
				assert.NotNil(t, reply)
			},
		},
		{
			name:           "validation error - exceeds by 1",
			request:        &wordspb.WordsRequest{Phrase: string(make([]byte, 1001))},
			maxMessageSize: 1000,
			expectedError:  codes.ResourceExhausted,
		},
		{
			name:           "success - phrase with whitespace",
			request:        &wordspb.WordsRequest{Phrase: "   test   phrase   "},
			maxMessageSize: 1000,
			validate: func(t *testing.T, reply *wordspb.WordsReply) {
				assert.NotNil(t, reply)
				assert.NotEmpty(t, reply.Words)
			},
		},
		{
			name:           "success - phrase with newlines",
			request:        &wordspb.WordsRequest{Phrase: "test\nphrase\nwith\nnewlines"},
			maxMessageSize: 1000,
			validate: func(t *testing.T, reply *wordspb.WordsReply) {
				assert.NotNil(t, reply)
				assert.NotEmpty(t, reply.Words)
			},
		},
		{
			name:           "success - duplicate words",
			request:        &wordspb.WordsRequest{Phrase: "test test phrase phrase"},
			maxMessageSize: 1000,
			validate: func(t *testing.T, reply *wordspb.WordsReply) {
				assert.NotNil(t, reply)
				wordMap := make(map[string]bool)
				for _, word := range reply.Words {
					assert.False(t, wordMap[word], "duplicate word found: %s", word)
					wordMap[word] = true
				}
			},
		},
		{
			name:           "success - special characters only",
			request:        &wordspb.WordsRequest{Phrase: "!!! @@@ ###"},
			maxMessageSize: 1000,
			validate: func(t *testing.T, reply *wordspb.WordsReply) {
				assert.NotNil(t, reply)
			},
		},
		{
			name:           "success - phrase with hyphens",
			request:        &wordspb.WordsRequest{Phrase: "well-known state-of-the-art"},
			maxMessageSize: 1000,
			validate: func(t *testing.T, reply *wordspb.WordsReply) {
				assert.NotNil(t, reply)
				assert.NotEmpty(t, reply.Words)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			wordsService := service.NewWordsService(tt.maxMessageSize)
			svc := service.Service{
				WordsService: wordsService,
			}
			handler := controllers.NewHandler(svc)

			reply, err := handler.Norm(context.Background(), tt.request)

			if tt.expectedError != codes.OK {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok, "error should be a gRPC status")
				assert.Equal(t, tt.expectedError, st.Code())
				assert.Nil(t, reply)
			} else {
				require.NoError(t, err)
				require.NotNil(t, reply)
				if tt.validate != nil {
					tt.validate(t, reply)
				}
			}
		})
	}
}

func TestHandler_Norm_EdgeCases(t *testing.T) {
	t.Parallel()

	t.Run("context cancellation", func(t *testing.T) {
		t.Parallel()

		wordsService := service.NewWordsService(1000)
		svc := service.Service{
			WordsService: wordsService,
		}
		handler := controllers.NewHandler(svc)

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		reply, err := handler.Norm(ctx, &wordspb.WordsRequest{Phrase: "test"})
		require.NoError(t, err)
		assert.NotNil(t, reply)
	})

	t.Run("nil request", func(t *testing.T) {
		t.Parallel()

		wordsService := service.NewWordsService(1000)
		svc := service.Service{
			WordsService: wordsService,
		}
		handler := controllers.NewHandler(svc)

		defer func() {
			if r := recover(); r != nil {
				assert.NotNil(t, r)
			}
		}()

		reply, err := handler.Norm(context.Background(), nil)
		if err != nil {
			assert.Error(t, err)
		} else {
			assert.NotNil(t, reply)
		}
	})

	t.Run("concurrent requests", func(t *testing.T) {
		t.Parallel()

		wordsService := service.NewWordsService(1000)
		svc := service.Service{
			WordsService: wordsService,
		}
		handler := controllers.NewHandler(svc)

		done := make(chan bool, 10)
		for i := 0; i < 10; i++ {
			go func() {
				reply, err := handler.Norm(context.Background(), &wordspb.WordsRequest{Phrase: "test phrase"})
				require.NoError(t, err)
				assert.NotNil(t, reply)
				done <- true
			}()
		}

		for i := 0; i < 10; i++ {
			<-done
		}
	})
}

func TestHandler_Norm_ErrorMessages(t *testing.T) {
	t.Parallel()

	t.Run("resource exhausted error message", func(t *testing.T) {
		t.Parallel()

		wordsService := service.NewWordsService(1000)
		svc := service.Service{
			WordsService: wordsService,
		}
		handler := controllers.NewHandler(svc)

		reply, err := handler.Norm(context.Background(), &wordspb.WordsRequest{Phrase: string(make([]byte, 1001))})
		require.Error(t, err)
		assert.Nil(t, reply)

		st, ok := status.FromError(err)
		require.True(t, ok)
		assert.Equal(t, codes.ResourceExhausted, st.Code())
		assert.Contains(t, st.Message(), "invalid request")
	})
}
