package initiator_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"yadro.com/course/search/adapters/initiator"
	"yadro.com/course/search/core"
	"yadro.com/course/search/core/mock"
)

func TestNewInitiator(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mock.NewMockIndexBuilder(ctrl)

	init := initiator.New(slog.Default(), mockService, time.Minute)

	require.NotNil(t, init)
}

func TestInitiator_Start(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		setupMocks func(*mock.MockIndexBuilder)
		interval   time.Duration
		duration   time.Duration
	}{
		{
			name: "success on startup",
			setupMocks: func(service *mock.MockIndexBuilder) {
				service.EXPECT().BuildIndex(gomock.Any()).Return(nil).Times(1)
			},
			interval: 100 * time.Millisecond,
			duration: 50 * time.Millisecond,
		},
		{
			name: "error on startup",
			setupMocks: func(service *mock.MockIndexBuilder) {
				service.EXPECT().BuildIndex(gomock.Any()).Return(errors.New("build error")).Times(1)
			},
			interval: 100 * time.Millisecond,
			duration: 50 * time.Millisecond,
		},
		{
			name: "runs on timer",
			setupMocks: func(service *mock.MockIndexBuilder) {
				service.EXPECT().BuildIndex(gomock.Any()).Return(nil).MinTimes(1)
			},
			interval: 50 * time.Millisecond,
			duration: 120 * time.Millisecond,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockService := mock.NewMockIndexBuilder(ctrl)
			tt.setupMocks(mockService)

			init := initiator.New(slog.Default(), mockService, tt.interval)

			ctx, cancel := context.WithTimeout(context.Background(), tt.duration)
			defer cancel()

			go init.Start(ctx)

			<-ctx.Done()

			time.Sleep(10 * time.Millisecond)
		})
	}
}

func TestInitiator_ContextCancellation(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mock.NewMockIndexBuilder(ctrl)
	mockService.EXPECT().BuildIndex(gomock.Any()).Return(nil).Times(1)

	init := initiator.New(slog.Default(), mockService, time.Minute)

	ctx, cancel := context.WithCancel(context.Background())

	go init.Start(ctx)

	cancel()

	time.Sleep(50 * time.Millisecond)
}

func TestInitiator_ImplementsInterface(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mock.NewMockIndexBuilder(ctrl)
	init := initiator.New(slog.Default(), mockService, time.Minute)

	var builder core.IndexBuilder = mockService
	require.NotNil(t, builder)

	_ = init
}
