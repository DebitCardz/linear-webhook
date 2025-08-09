package services

import (
	"context"
	"errors"

	"github.com/DebitCardz/linear-webhook/internal/notify"
	"github.com/DebitCardz/linear-webhook/pkg/linear"
)

var (
	ErrInvalidActor = errors.New("invalid actor provided")
)

type linearService struct {
	linearClient *linear.Client
	notifier     notify.Notifier
}

func NewLinearService(
	client *linear.Client,
	notify notify.Notifier,
) LinearDispatcher {
	return &linearService{
		linearClient: client,
		notifier:     notify,
	}
}

func (s *linearService) OnIssueCreated(ctx context.Context, e Event) error {
	actorId := e.extractActorId()
	if actorId == "" {
		return ErrInvalidActor
	}

	profile, err := s.linearClient.SimpleProfile(ctx, actorId)
	if err != nil {
		return err
	}

	data := e.Payload["data"].(map[string]any)
	stateData := data["state"].(map[string]any)

	msg := &notify.IssueCreated{
		ActorName:         profile.Name,
		ActorAvatarUrl:    profile.AvatarUrl,
		Url:               getString(e.Payload, "url"),
		IssueIdentifier:   getString(data, "identifier"),
		IssueTitle:        getString(data, "title"),
		IssueDescription:  getString(data, "description"),
		IssuePriorityName: getString(data, "priorityLabel"),
		IssueStateName:    getString(stateData, "name"),
		IssueStateColor:   getString(stateData, "color"),
	}

	return s.notifier.OnIssueCreated(msg)
}

func (s *linearService) OnIssueUpdated(ctx context.Context, e Event) error {
	actorId := e.extractActorId()
	if actorId == "" {
		return ErrInvalidActor
	}

	data := e.Payload["data"].(map[string]any)
	stateData := data["state"].(map[string]any)

	updatedFromData := e.Payload["updatedFrom"].(map[string]any)
	// we don't care about this update.
	if !containsKey(updatedFromData, "stateId") && !containsKey(updatedFromData, "title") {
		return nil
	}

	profile, err := s.linearClient.SimpleProfile(ctx, actorId)
	if err != nil {
		return err
	}

	msg := &notify.IssueUpdated{
		ActorName:         profile.Name,
		ActorAvatarUrl:    profile.AvatarUrl,
		Url:               getString(e.Payload, "url"),
		IssueIdentifier:   getString(data, "identifier"),
		IssueTitle:        getString(data, "title"),
		IssueDescription:  getString(data, "description"),
		IssuePriorityName: getString(data, "priorityLabel"),
		IssueStateName:    getString(stateData, "name"),
		IssueStateColor:   getString(stateData, "color"),
	}

	return s.notifier.OnIssueUpdated(msg)
}

func (s *linearService) OnCommentCreated(ctx context.Context, e Event) error {
	actorId := e.extractActorId()
	if actorId == "" {
		return ErrInvalidActor
	}

	profile, err := s.linearClient.SimpleProfile(ctx, actorId)
	if err != nil {
		return err
	}

	data := e.Payload["data"].(map[string]any)
	issueData := data["issue"].(map[string]any)

	msg := &notify.CommentCreated{
		ActorName:       profile.Name,
		ActorAvatarUrl:  profile.AvatarUrl,
		Message:         getString(data, "body"),
		Url:             getString(e.Payload, "url"),
		IssueIdentifier: getString(issueData, "identifier"),
		IssueTitle:      getString(issueData, "title"),
	}

	return s.notifier.OnCommentCreated(msg)
}

func (e Event) extractActorId() string {
	return e.Payload["actor"].(map[string]any)["id"].(string)
}

func getString(m map[string]any, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func containsKey[K comparable, V any](m map[K]V, key K) bool {
	_, ok := m[key]
	return ok
}
