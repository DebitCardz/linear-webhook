package linear

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"time"
)

type Client struct {
	apiKey     string
	endpoint   string
	httpClient *http.Client
}

func New(secret string) *Client {
	return &Client{
		apiKey:     secret,
		endpoint:   LinearApi,
		httpClient: &http.Client{Timeout: 5 * time.Second},
	}
}

func (c *Client) do(ctx context.Context, query string, vars map[string]any, out any) error {
	b, _ := json.Marshal(gqlReq{Query: query, Variables: vars})

	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", c.apiKey)

	res, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}

	defer res.Body.Close()
	if err := json.NewDecoder(res.Body).Decode(out); err != nil {
		return err
	}

	return nil
}
