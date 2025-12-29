package words

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	"yadro.com/course/api/core"
	wordspb "yadro.com/course/proto/words"
)

type Client struct {
	targetAddress string
	logger        *slog.Logger
	conn          *grpc.ClientConn
	rpc           wordspb.WordsClient
}

func NewClient(address string, logger *slog.Logger) (*Client, error) {
	if address == "" {
		return nil, errors.New("words address must not be empty")
	}

	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("dial words %q: %s", address, err.Error())
	}

	return &Client{
		targetAddress: address,
		logger:        logger,
		conn:          conn,
		rpc:           wordspb.NewWordsClient(conn),
	}, nil
}

func (c *Client) Norm(ctx context.Context, phrase string) ([]string, error) {
	resp, err := c.rpc.Norm(ctx, &wordspb.WordsRequest{Phrase: phrase})
	if err != nil {
		return nil, mapGrpcError(err)
	}

	return resp.GetWords(), nil
}

func (c *Client) Ping(ctx context.Context) error {
	_, err := c.rpc.Ping(ctx, &emptypb.Empty{})
	if err != nil {
		return mapGrpcError(err)
	}

	return nil
}

func (c *Client) Close() error {
	if c.conn == nil {
		return nil
	}

	return c.conn.Close()
}

func mapGrpcError(err error) error {
	if err == nil {
		return nil
	}

	if st, ok := status.FromError(err); ok {
		switch st.Code() {
		case codes.ResourceExhausted:
			return core.ErrWordsOverloaded
		case codes.Unavailable:
			return core.ErrWordsUnavailable
		case codes.Internal:
			return core.ErrWordsInternal
		}
	}

	return fmt.Errorf("words rpc failed: %s", err.Error())
}
