package linear

import (
	"context"
	"errors"
)

type gqlReq struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables,omitempty"`
}

type gqlError struct {
	Message string `json:"message"`
}

type gqlResp[T any] struct {
	Data   T          `json:"data"`
	Errors []gqlError `json:"errors"`
}

func (c *Client) SimpleProfile(ctx context.Context, userId string) (*SimpleUser, error) {
	var resp gqlResp[struct {
		User SimpleUser `json:"user"`
	}]

	if err := c.do(ctx, NameAndAvatarQuery, map[string]any{"id": userId}, &resp); err != nil {
		return nil, err
	}

	if len(resp.Errors) > 0 {
		return nil, errors.New(resp.Errors[0].Message)
	}

	return &resp.Data.User, nil
}
