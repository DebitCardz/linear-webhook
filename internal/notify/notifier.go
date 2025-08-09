package notify

type Notifier interface {
	OnIssueCreated(msg *IssueCreated) error
	OnIssueUpdated(msg *IssueUpdated) error

	OnCommentCreated(msg *CommentCreated) error
}

type IssueCreated struct {
	ActorName         string
	ActorAvatarUrl    string
	Url               string
	IssueIdentifier   string
	IssueTitle        string
	IssueDescription  string
	IssuePriorityName string
	IssueStateName    string
	IssueStateColor   string
}

type IssueUpdated struct {
	ActorName         string
	ActorAvatarUrl    string
	Url               string
	IssueIdentifier   string
	IssueTitle        string
	IssueDescription  string
	IssuePriorityName string
	IssueStateName    string
	IssueStateColor   string
}

type CommentCreated struct {
	ActorName       string
	ActorAvatarUrl  string
	Url             string
	IssueIdentifier string
	IssueTitle      string
	Message         string
}
