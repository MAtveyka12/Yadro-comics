package grpc_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	updatepb "yadro.com/course/proto/update"
	"yadro.com/course/update/adapters/grpc"
	"yadro.com/course/update/core"
	"yadro.com/course/update/core/mock"
)

func TestServer_Ping(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mock.NewMockUpdater(ctrl)
	server := grpc.NewServer(mockService, nil, slog.Default())

	ctx := context.Background()
	req := &emptypb.Empty{}

	resp, err := server.Ping(ctx, req)

	require.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestServer_Status(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		setupMocks     func(*mock.MockUpdater)
		expectedStatus updatepb.Status
		expectedError  codes.Code
	}{
		{
			name: "status running",
			setupMocks: func(service *mock.MockUpdater) {
				service.EXPECT().Status(gomock.Any()).Return(core.StatusRunning)
			},
			expectedStatus: updatepb.Status_STATUS_RUNNING,
			expectedError:  codes.OK,
		},
		{
			name: "status idle",
			setupMocks: func(service *mock.MockUpdater) {
				service.EXPECT().Status(gomock.Any()).Return(core.StatusIdle)
			},
			expectedStatus: updatepb.Status_STATUS_IDLE,
			expectedError:  codes.OK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockService := mock.NewMockUpdater(ctrl)
			tt.setupMocks(mockService)

			server := grpc.NewServer(mockService, nil, slog.Default())

			ctx := context.Background()
			req := &emptypb.Empty{}

			resp, err := server.Status(ctx, req)

			if tt.expectedError != codes.OK {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				assert.Equal(t, tt.expectedError, st.Code())
			} else {
				require.NoError(t, err)
				assert.NotNil(t, resp)
				assert.Equal(t, tt.expectedStatus, resp.Status)
			}
		})
	}
}

func TestServer_Update(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		setupMocks    func(*mock.MockUpdater)
		expectedError codes.Code
	}{
		{
			name: "success",
			setupMocks: func(service *mock.MockUpdater) {
				service.EXPECT().Update(gomock.Any()).Return(nil)
			},
			expectedError: codes.OK,
		},
		{
			name: "update in progress",
			setupMocks: func(service *mock.MockUpdater) {
				service.EXPECT().Update(gomock.Any()).Return(core.ErrUpdateInProgress)
			},
			expectedError: codes.AlreadyExists,
		},
		{
			name: "service error",
			setupMocks: func(service *mock.MockUpdater) {
				service.EXPECT().Update(gomock.Any()).Return(errors.New("internal error"))
			},
			expectedError: codes.Internal,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockService := mock.NewMockUpdater(ctrl)
			tt.setupMocks(mockService)

			server := grpc.NewServer(mockService, nil, slog.Default())

			ctx := context.Background()
			req := &emptypb.Empty{}

			resp, err := server.Update(ctx, req)

			if tt.expectedError != codes.OK {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				assert.Equal(t, tt.expectedError, st.Code())
			} else {
				require.NoError(t, err)
				assert.NotNil(t, resp)
			}
		})
	}
}

func TestServer_Stats(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		setupMocks    func(*mock.MockUpdater)
		validate      func(*testing.T, *updatepb.StatsReply)
		expectedError codes.Code
	}{
		{
			name: "success",
			setupMocks: func(service *mock.MockUpdater) {
				service.EXPECT().Stats(gomock.Any()).Return(core.ServiceStats{
					DBStats: core.DBStats{
						WordsTotal:    100,
						WordsUnique:   50,
						ComicsFetched: 10,
					},
					ComicsTotal: 15,
				}, nil)
			},
			validate: func(t *testing.T, resp *updatepb.StatsReply) {
				assert.Equal(t, int64(100), resp.WordsTotal)
				assert.Equal(t, int64(50), resp.WordsUnique)
				assert.Equal(t, int64(10), resp.ComicsFetched)
				assert.Equal(t, int64(15), resp.ComicsTotal)
			},
			expectedError: codes.OK,
		},
		{
			name: "service error",
			setupMocks: func(service *mock.MockUpdater) {
				service.EXPECT().Stats(gomock.Any()).Return(core.ServiceStats{}, errors.New("stats error"))
			},
			expectedError: codes.Internal,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockService := mock.NewMockUpdater(ctrl)
			tt.setupMocks(mockService)

			server := grpc.NewServer(mockService, nil, slog.Default())

			ctx := context.Background()
			req := &emptypb.Empty{}

			resp, err := server.Stats(ctx, req)

			if tt.expectedError != codes.OK {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				assert.Equal(t, tt.expectedError, st.Code())
			} else {
				require.NoError(t, err)
				assert.NotNil(t, resp)
				if tt.validate != nil {
					tt.validate(t, resp)
				}
			}
		})
	}
}

func TestServer_Drop(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		setupMocks    func(*mock.MockUpdater)
		expectedError codes.Code
	}{
		{
			name: "success",
			setupMocks: func(service *mock.MockUpdater) {
				service.EXPECT().Drop(gomock.Any()).Return(nil)
			},
			expectedError: codes.OK,
		},
		{
			name: "service error",
			setupMocks: func(service *mock.MockUpdater) {
				service.EXPECT().Drop(gomock.Any()).Return(errors.New("drop error"))
			},
			expectedError: codes.Internal,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockService := mock.NewMockUpdater(ctrl)
			tt.setupMocks(mockService)

			server := grpc.NewServer(mockService, nil, slog.Default())

			ctx := context.Background()
			req := &emptypb.Empty{}

			resp, err := server.Drop(ctx, req)

			if tt.expectedError != codes.OK {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				assert.Equal(t, tt.expectedError, st.Code())
			} else {
				require.NoError(t, err)
				assert.NotNil(t, resp)
			}
		})
	}
}

