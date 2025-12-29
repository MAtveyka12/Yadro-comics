package update

import (
	"context"
	"fmt"
	"log/slog"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	"yadro.com/course/api/core"
	updatepb "yadro.com/course/proto/update"
)

type Client struct {
	log    *slog.Logger
	conn   *grpc.ClientConn
	client updatepb.UpdateClient
}

func NewClient(address string, log *slog.Logger) (*Client, error) {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("dial update service: %w", err)
	}

	return &Client{
		client: updatepb.NewUpdateClient(conn),
		conn:   conn,
		log:    log,
	}, nil
}

func (c *Client) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}

	return nil
}

func (c Client) Ping(ctx context.Context) error {
	_, err := c.client.Ping(ctx, &emptypb.Empty{})
	if err != nil {
		return fmt.Errorf("ping failed: %w", err)
	}

	return nil
}

func (c Client) Status(ctx context.Context) (core.UpdateStatus, error) {
	resp, err := c.client.Status(ctx, &emptypb.Empty{})
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			return core.StatusUpdateUnknown, fmt.Errorf("status request failed: %s", st.Message())
		}

		return core.StatusUpdateUnknown, fmt.Errorf("status request failed: %w", err)
	}

	switch resp.Status {
	case updatepb.Status_STATUS_RUNNING:
		return core.StatusUpdateRunning, nil
	case updatepb.Status_STATUS_IDLE:
		return core.StatusUpdateIdle, nil
	default:
		return core.StatusUpdateUnknown, nil
	}
}

func (c Client) Stats(ctx context.Context) (core.UpdateStats, error) {
	resp, err := c.client.Stats(ctx, &emptypb.Empty{})
	if err != nil {
		return core.UpdateStats{}, fmt.Errorf("stats request failed: %w", err)
	}

	return core.UpdateStats{
		WordsTotal:    int(resp.WordsTotal),
		WordsUnique:   int(resp.WordsUnique),
		ComicsFetched: int(resp.ComicsFetched),
		ComicsTotal:   int(resp.ComicsTotal),
	}, nil
}

func (c Client) Update(ctx context.Context) error {
	_, err := c.client.Update(ctx, &emptypb.Empty{})
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			if st.Code() == 6 {
				return core.ErrUpdateInProgress
			}
		}

		return fmt.Errorf("update failed: %w", err)
	}

	return nil
}

func (c Client) Drop(ctx context.Context) error {
	_, err := c.client.Drop(ctx, &emptypb.Empty{})
	if err != nil {
		return fmt.Errorf("drop failed: %w", err)
	}

	return nil
}
