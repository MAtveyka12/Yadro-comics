package xkcd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"yadro.com/course/update/core"
)

type Client struct {
	log    *slog.Logger
	client http.Client
	url    string
}

type xkcdResponse struct {
	Num        int    `json:"num"`
	Img        string `json:"img"`
	Title      string `json:"title"`
	SafeTitle  string `json:"safe_title"`
	Transcript string `json:"transcript"`
	Alt        string `json:"alt"`
}

func NewClient(url string, timeout time.Duration, log *slog.Logger) (*Client, error) {
	if url == "" {
		return nil, fmt.Errorf("empty base url specified")
	}

	return &Client{
		client: http.Client{Timeout: timeout},
		log:    log,
		url:    url,
	}, nil
}

func (c Client) requestJSON(ctx context.Context, url string, out any) error {
	const maxAttempts = 5

	backoff := time.Second

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return fmt.Errorf("create request: %s", err.Error())
		}

		resp, err := c.client.Do(req)
		if err == nil && resp != nil && resp.StatusCode == http.StatusOK {
			defer func() {
				if err := resp.Body.Close(); err != nil {
					c.log.Error("Failed to close response body:", "error", err)
				}
			}()

			if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
				return fmt.Errorf("decode response: %s", err.Error())
			}

			return nil
		}

		var status int
		var bodySnippet string
		if resp != nil {
			status = resp.StatusCode

			b, _ := io.ReadAll(resp.Body)

			_ = resp.Body.Close()
			if len(b) > 256 {
				b = b[:256]
			}

			bodySnippet = string(b)
		}

		if attempt == maxAttempts {
			if err != nil {
				return fmt.Errorf("do request: %s", err.Error())
			}

			return fmt.Errorf("unexpected status %d: %s", status, bodySnippet)
		}

		c.log.Warn("xkcd request failed, will retry", "attempt", attempt, "status", status, "error", err)
		time.Sleep(backoff)

		if backoff < 8*time.Second {
			backoff *= 2
		}
	}

	return fmt.Errorf("unreachable")
}

func (c Client) Get(ctx context.Context, id int) (core.XKCDInfo, error) {
	baseURL := strings.TrimSuffix(c.url, "/")
	url := fmt.Sprintf("%s/%d/info.0.json", baseURL, id)

	var xkcdResp xkcdResponse
	if err := c.requestJSON(ctx, url, &xkcdResp); err != nil {
		return core.XKCDInfo{}, err
	}

	return core.XKCDInfo{
		ID:         xkcdResp.Num,
		URL:        xkcdResp.Img,
		Title:      xkcdResp.Title,
		SafeTitle:  xkcdResp.SafeTitle,
		Transcript: xkcdResp.Transcript,
		Alt:        xkcdResp.Alt,
	}, nil
}

func (c Client) LastID(ctx context.Context) (int, error) {
	baseURL := strings.TrimSuffix(c.url, "/")
	url := fmt.Sprintf("%s/info.0.json", baseURL)

	var xkcdResp xkcdResponse
	if err := c.requestJSON(ctx, url, &xkcdResp); err != nil {
		return 0, err
	}

	return xkcdResp.Num, nil
}
