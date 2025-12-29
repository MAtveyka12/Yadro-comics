package words

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	wordspb "yadro.com/course/proto/words"
)

type Client struct {
	conn   *grpc.ClientConn
	client wordspb.WordsClient
}

func NewClient(address string) (*Client, error) {
	if address == "" {
		return nil, fmt.Errorf("words address must be set")
	}

	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("dial words service: %w", err)
	}

	return &Client{
		conn:   conn,
		client: wordspb.NewWordsClient(conn),
	}, nil
}

func (c *Client) Close() error {
	if c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

func (c *Client) Norm(ctx context.Context, phrase string) ([]string, error) {
	resp, err := c.client.Norm(ctx, &wordspb.WordsRequest{Phrase: phrase})
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			return nil, fmt.Errorf("words normalization failed: %s", st.Message())
		}
		return nil, fmt.Errorf("words normalization failed: %w", err)
	}

	return resp.GetWords(), nil
}

