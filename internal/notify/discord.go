package notify

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/DebitCardz/linear-webhook/pkg/linear"
	discordwebhook "github.com/bensch777/discord-webhook-golang"
)

const (
	maxTitleLength       = 256
	maxDescriptionLength = 4096
)

type DiscordNotifier struct {
	webhookUrl string
}

func NewDiscordNotificationDispatcher(webhookUrl string) Notifier {
	return &DiscordNotifier{
		webhookUrl: webhookUrl,
	}
}

func (d *DiscordNotifier) OnIssueCreated(msg *IssueCreated) error {
	embed := discordwebhook.Embed{
		Author: discordwebhook.Author{
			Name: "Issue Created [" + msg.IssueIdentifier + "]",
		},
		Title:     truncate(msg.IssueTitle, maxTitleLength),
		Timestamp: time.Now(),
		Color:     hexToInt(msg.IssueStateColor),
		Footer: discordwebhook.Footer{
			Text:     msg.ActorName,
			Icon_url: msg.ActorAvatarUrl,
		},
		Description: truncate(msg.IssueDescription, maxDescriptionLength),
		Url:         msg.Url,
		Fields: []discordwebhook.Field{
			{
				Name:   "Priority",
				Value:  msg.IssuePriorityName,
				Inline: true,
			},
			{
				Name:   "State",
				Value:  msg.IssueStateName,
				Inline: true,
			},
		},
	}

	return d.sendEmbed(embed)
}

func (d *DiscordNotifier) OnIssueUpdated(msg *IssueUpdated) error {
	embed := discordwebhook.Embed{
		Author: discordwebhook.Author{
			Name: "Issue Updated [" + msg.IssueIdentifier + "]",
		},
		Title:     truncate(msg.IssueTitle, maxTitleLength),
		Timestamp: time.Now(),
		Color:     hexToInt(msg.IssueStateColor),
		Footer: discordwebhook.Footer{
			Text:     msg.ActorName,
			Icon_url: msg.ActorAvatarUrl,
		},
		Description: truncate(msg.IssueDescription, maxDescriptionLength),
		Url:         msg.Url,
		Fields: []discordwebhook.Field{
			{
				Name:   "Priority",
				Value:  msg.IssuePriorityName,
				Inline: true,
			},
			{
				Name:   "State",
				Value:  msg.IssueStateName,
				Inline: true,
			},
		},
	}

	return d.sendEmbed(embed)
}

func (d *DiscordNotifier) OnCommentCreated(msg *CommentCreated) error {
	embed := discordwebhook.Embed{
		Author: discordwebhook.Author{
			Name: "Comment [" + msg.IssueIdentifier + "]",
		},
		Title:       truncate(msg.IssueTitle, maxTitleLength),
		Url:         msg.Url,
		Description: truncate(msg.Message, maxDescriptionLength),
		Timestamp:   time.Now(),
		Color:       hexToInt(linear.MagicBlue),
		Footer: discordwebhook.Footer{
			Text:     msg.ActorName,
			Icon_url: msg.ActorAvatarUrl,
		},
	}

	return d.sendEmbed(embed)
}

func (d *DiscordNotifier) sendEmbed(embeds discordwebhook.Embed) error {
	hook := discordwebhook.Hook{
		Username:   "Linear",
		Avatar_url: linear.LinearAvatarUrl,
		Embeds:     []discordwebhook.Embed{embeds},
	}

	payload, err := json.Marshal(hook)
	if err != nil {
		return err
	}

	if err := discordwebhook.ExecuteWebhook(d.webhookUrl, payload); err != nil {
		return err
	}

	return err
}

func hexToInt(s string) int {
	// pre-process.
	s = strings.TrimPrefix(s, "#")
	s = strings.TrimPrefix(s, "0x")
	s = strings.TrimPrefix(s, "0X")

	v, err := strconv.ParseUint(s, 16, 0)
	if err != nil {
		return 0
	}

	return int(v)
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}

	if maxLen <= 3 {
		return "..."
	}

	return s[:maxLen-3] + "..."
}
