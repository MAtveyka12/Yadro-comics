package controllers_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/emptypb"

	"yadro.com/course/words/internal/controllers"
	"yadro.com/course/words/internal/service"
)

func TestHandler_Ping(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		request  *emptypb.Empty
		validate func(*testing.T, *emptypb.Empty)
	}{
		{
			name:    "success with empty request",
			request: &emptypb.Empty{},
			validate: func(t *testing.T, reply *emptypb.Empty) {
				assert.NotNil(t, reply)
			},
		},
		{
			name:    "success with nil request",
			request: nil,
			validate: func(t *testing.T, reply *emptypb.Empty) {
				assert.NotNil(t, reply)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			svc := service.Service{
				WordsService: service.NewWordsService(1000),
			}
			handler := controllers.NewHandler(svc)

			reply, err := handler.Ping(context.Background(), tt.request)

			require.NoError(t, err)
			if tt.validate != nil {
				tt.validate(t, reply)
			}
		})
	}
}

func TestHandler_Ping_EdgeCases(t *testing.T) {
	t.Parallel()

	t.Run("context cancellation", func(t *testing.T) {
		t.Parallel()

		svc := service.Service{
			WordsService: service.NewWordsService(1000),
		}
		handler := controllers.NewHandler(svc)

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		reply, err := handler.Ping(ctx, &emptypb.Empty{})
		require.NoError(t, err)
		assert.NotNil(t, reply)
	})

	t.Run("multiple concurrent pings", func(t *testing.T) {
		t.Parallel()

		svc := service.Service{
			WordsService: service.NewWordsService(1000),
		}
		handler := controllers.NewHandler(svc)

		done := make(chan bool, 10)
		for i := 0; i < 10; i++ {
			go func() {
				reply, err := handler.Ping(context.Background(), &emptypb.Empty{})
				require.NoError(t, err)
				assert.NotNil(t, reply)
				done <- true
			}()
		}

		for i := 0; i < 10; i++ {
			<-done
		}
	})

	t.Run("ping with timeout context", func(t *testing.T) {
		t.Parallel()

		svc := service.Service{
			WordsService: service.NewWordsService(1000),
		}
		handler := controllers.NewHandler(svc)

		ctx, cancel := context.WithTimeout(context.Background(), 0)
		defer cancel()

		reply, err := handler.Ping(ctx, &emptypb.Empty{})
		require.NoError(t, err)
		assert.NotNil(t, reply)
	})
}
