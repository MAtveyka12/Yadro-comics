package grpc_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	searchpb "yadro.com/course/proto/search"
	"yadro.com/course/search/adapters/grpc"
	"yadro.com/course/search/core"
	"yadro.com/course/search/core/mock"
)

func TestServer_Ping(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mock.NewMockSearcher(ctrl)
	server := grpc.NewServer(mockService)

	ctx := context.Background()
	req := &emptypb.Empty{}

	resp, err := server.Ping(ctx, req)

	require.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestServer_Find(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		request       *searchpb.SearchRequest
		setupMocks    func(*mock.MockSearcher)
		expectedError codes.Code
		validate      func(*testing.T, *searchpb.SearchReply)
	}{
		{
			name:    "success",
			request: &searchpb.SearchRequest{Phrase: "test phrase", Limit: 10},
			setupMocks: func(service *mock.MockSearcher) {
				service.EXPECT().Search(gomock.Any(), "test phrase", 10).Return([]core.Comic{
					{ID: 1, URL: "https://xkcd.com/1/"},
					{ID: 2, URL: "https://xkcd.com/2/"},
				}, nil)
			},
			validate: func(t *testing.T, reply *searchpb.SearchReply) {
				assert.Equal(t, int64(2), reply.Total)
				require.Len(t, reply.Comics, 2)
				assert.Equal(t, int64(1), reply.Comics[0].Id)
				assert.Equal(t, "https://xkcd.com/1/", reply.Comics[0].Url)
				assert.Equal(t, int64(2), reply.Comics[1].Id)
				assert.Equal(t, "https://xkcd.com/2/", reply.Comics[1].Url)
			},
			expectedError: codes.OK,
		},
		{
			name:    "empty result",
			request: &searchpb.SearchRequest{Phrase: "test", Limit: 10},
			setupMocks: func(service *mock.MockSearcher) {
				service.EXPECT().Search(gomock.Any(), "test", 10).Return([]core.Comic{}, nil)
			},
			validate: func(t *testing.T, reply *searchpb.SearchReply) {
				assert.Equal(t, int64(0), reply.Total)
				assert.Empty(t, reply.Comics)
			},
			expectedError: codes.OK,
		},
		{
			name:    "empty phrase error",
			request: &searchpb.SearchRequest{Phrase: "", Limit: 10},
			setupMocks: func(service *mock.MockSearcher) {
				service.EXPECT().Search(gomock.Any(), "", 10).Return(nil, core.ErrEmptyPhrase)
			},
			expectedError: codes.InvalidArgument,
		},
		{
			name:    "no search terms error",
			request: &searchpb.SearchRequest{Phrase: "test", Limit: 10},
			setupMocks: func(service *mock.MockSearcher) {
				service.EXPECT().Search(gomock.Any(), "test", 10).Return(nil, core.ErrNoSearchTerms)
			},
			expectedError: codes.InvalidArgument,
		},
		{
			name:    "too many requests error",
			request: &searchpb.SearchRequest{Phrase: "test", Limit: 1000},
			setupMocks: func(service *mock.MockSearcher) {
				service.EXPECT().Search(gomock.Any(), "test", 1000).Return(nil, core.ErrTooManyRequests)
			},
			expectedError: codes.InvalidArgument,
		},
		{
			name:    "internal error",
			request: &searchpb.SearchRequest{Phrase: "test", Limit: 10},
			setupMocks: func(service *mock.MockSearcher) {
				service.EXPECT().Search(gomock.Any(), "test", 10).Return(nil, errors.New("internal error"))
			},
			expectedError: codes.Internal,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockService := mock.NewMockSearcher(ctrl)
			tt.setupMocks(mockService)

			server := grpc.NewServer(mockService)

			ctx := context.Background()
			reply, err := server.Find(ctx, tt.request)

			if tt.expectedError != codes.OK {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				assert.Equal(t, tt.expectedError, st.Code())
			} else {
				require.NoError(t, err)
				assert.NotNil(t, reply)
				if tt.validate != nil {
					tt.validate(t, reply)
				}
			}
		})
	}
}

func TestServer_FindIndex(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		request       *searchpb.SearchRequest
		setupMocks    func(*mock.MockSearcher)
		expectedError codes.Code
		validate      func(*testing.T, *searchpb.SearchReply)
	}{
		{
			name:    "success",
			request: &searchpb.SearchRequest{Phrase: "test phrase", Limit: 10},
			setupMocks: func(service *mock.MockSearcher) {
				service.EXPECT().SearchIndex(gomock.Any(), "test phrase", 10).Return([]core.Comic{
					{ID: 1, URL: "https://xkcd.com/1/"},
				}, nil)
			},
			validate: func(t *testing.T, reply *searchpb.SearchReply) {
				assert.Equal(t, int64(1), reply.Total)
				require.Len(t, reply.Comics, 1)
				assert.Equal(t, int64(1), reply.Comics[0].Id)
			},
			expectedError: codes.OK,
		},
		{
			name:    "empty phrase error",
			request: &searchpb.SearchRequest{Phrase: "", Limit: 10},
			setupMocks: func(service *mock.MockSearcher) {
				service.EXPECT().SearchIndex(gomock.Any(), "", 10).Return(nil, core.ErrEmptyPhrase)
			},
			expectedError: codes.InvalidArgument,
		},
		{
			name:    "no search terms error",
			request: &searchpb.SearchRequest{Phrase: "test", Limit: 10},
			setupMocks: func(service *mock.MockSearcher) {
				service.EXPECT().SearchIndex(gomock.Any(), "test", 10).Return(nil, core.ErrNoSearchTerms)
			},
			expectedError: codes.InvalidArgument,
		},
		{
			name:    "too many requests error",
			request: &searchpb.SearchRequest{Phrase: "test", Limit: 1000},
			setupMocks: func(service *mock.MockSearcher) {
				service.EXPECT().SearchIndex(gomock.Any(), "test", 1000).Return(nil, core.ErrTooManyRequests)
			},
			expectedError: codes.InvalidArgument,
		},
		{
			name:    "internal error",
			request: &searchpb.SearchRequest{Phrase: "test", Limit: 10},
			setupMocks: func(service *mock.MockSearcher) {
				service.EXPECT().SearchIndex(gomock.Any(), "test", 10).Return(nil, errors.New("internal error"))
			},
			expectedError: codes.Internal,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockService := mock.NewMockSearcher(ctrl)
			tt.setupMocks(mockService)

			server := grpc.NewServer(mockService)

			ctx := context.Background()
			reply, err := server.FindIndex(ctx, tt.request)

			if tt.expectedError != codes.OK {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				assert.Equal(t, tt.expectedError, st.Code())
			} else {
				require.NoError(t, err)
				assert.NotNil(t, reply)
				if tt.validate != nil {
					tt.validate(t, reply)
				}
			}
		})
	}
}

