package services

import (
	"context"
)

type Event struct {
	Action  string
	Type    string
	Payload map[string]any
}

type LinearDispatcher interface {
	OnIssueCreated(ctx context.Context, e Event) error
	OnIssueUpdated(ctx context.Context, e Event) error

	OnCommentCreated(ctx context.Context, e Event) error
}

type EventDispatcher struct {
	linear LinearDispatcher
}

func NewEventDispatcher(linear LinearDispatcher) *EventDispatcher {
	return &EventDispatcher{
		linear: linear,
	}
}

func (d *EventDispatcher) Dispatch(ctx context.Context, e Event) error {
	switch {
	case e.Type == "Issue" && e.Action == "create":
		return d.linear.OnIssueCreated(ctx, e)
	case e.Type == "Issue" && e.Action == "update":
		return d.linear.OnIssueUpdated(ctx, e)
	case e.Type == "Comment" && e.Action == "create":
		return d.linear.OnCommentCreated(ctx, e)
	default:
		return nil
	}
}
