package search

import (
	"context"
	"fmt"
	"log/slog"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	"yadro.com/course/api/core"
	searchpb "yadro.com/course/proto/search"
)

type Client struct {
	log    *slog.Logger
	conn   *grpc.ClientConn
	client searchpb.SearchClient
}

func NewClient(address string, log *slog.Logger) (*Client, error) {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("dial search service: %w", err)
	}

	return &Client{
		log:    log,
		conn:   conn,
		client: searchpb.NewSearchClient(conn),
	}, nil
}

func (c *Client) Close() error {
	if c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

func (c Client) Ping(ctx context.Context) error {
	_, err := c.client.Ping(ctx, &emptypb.Empty{})
	if err != nil {
		return fmt.Errorf("search ping failed: %w", err)
	}

	return nil
}

func (c Client) Search(ctx context.Context, phrase string, limit int) ([]core.Comics, error) {
	resp, err := c.client.Find(ctx, &searchpb.SearchRequest{
		Phrase: phrase,
		Limit:  int64(limit),
	})
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.InvalidArgument {
			return nil, core.ErrInvalidSearchQuery
		}

		return nil, fmt.Errorf("search request failed: %w", err)
	}

	comics := make([]core.Comics, 0, len(resp.GetComics()))
	for _, comic := range resp.GetComics() {
		comics = append(comics, core.Comics{
			ID:  int(comic.GetId()),
			URL: comic.GetUrl(),
		})
	}

	return comics, nil
}

func (c Client) SearchIndex(ctx context.Context, phrase string, limit int) ([]core.Comics, error) {
	resp, err := c.client.FindIndex(ctx, &searchpb.SearchRequest{
		Phrase: phrase,
		Limit:  int64(limit),
	})
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.InvalidArgument {
			return nil, core.ErrInvalidSearchQuery
		}

		return nil, fmt.Errorf("index search request failed: %w", err)
	}

	comics := make([]core.Comics, 0, len(resp.GetComics()))
	for _, comic := range resp.GetComics() {
		comics = append(comics, core.Comics{
			ID:  int(comic.GetId()),
			URL: comic.GetUrl(),
		})
	}

	return comics, nil
}

