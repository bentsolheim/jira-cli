package jira

// User represents a Jira user.
type User struct {
	Key          string `json:"key"`
	Name         string `json:"name"`
	DisplayName  string `json:"displayName"`
	EmailAddress string `json:"emailAddress"`
}

// Issue represents a Jira issue.
type Issue struct {
	Key    string      `json:"key"`
	Self   string      `json:"self"`
	Fields IssueFields `json:"fields"`

	// EpicChildren holds issues belonging to this epic.
	// Not populated from JSON — filled by a separate API call.
	EpicChildren []Issue `json:"-"`
}

// IssueFields contains the fields of a Jira issue.
type IssueFields struct {
	Summary     string      `json:"summary"`
	Description string      `json:"description"`
	Status      *Status     `json:"status"`
	Priority    *Priority   `json:"priority"`
	Assignee    *User       `json:"assignee"`
	Reporter    *User       `json:"reporter"`
	IssueType   *IssueType  `json:"issuetype"`
	Project     *Project    `json:"project"`
	Created     string      `json:"created"`
	Updated     string      `json:"updated"`
	Labels      []string    `json:"labels"`
	Components  []Component `json:"components"`
	Comment     *Comments   `json:"comment"`
	IssueLinks  []IssueLink `json:"issuelinks"`
	Subtasks    []Issue     `json:"subtasks"`
	Parent      *Issue      `json:"parent"`
	Resolution  *Resolution `json:"resolution"`
	EpicLink    string      `json:"customfield_10761"`
	ParentLink  string      `json:"customfield_13677"`
}

// Status represents an issue status.
type Status struct {
	Name string `json:"name"`
}

// Priority represents an issue priority.
type Priority struct {
	Name string `json:"name"`
}

// IssueType represents the type of an issue.
type IssueType struct {
	Name    string `json:"name"`
	Subtask bool   `json:"subtask"`
}

// Project represents a Jira project.
type Project struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

// Component represents a project component.
type Component struct {
	Name string `json:"name"`
}

// Comments wraps a list of comments.
type Comments struct {
	Comments []Comment `json:"comments"`
	Total    int       `json:"total"`
}

// Comment represents an issue comment.
type Comment struct {
	ID      string `json:"id"`
	Author  *User  `json:"author"`
	Body    string `json:"body"`
	Created string `json:"created"`
	Updated string `json:"updated"`
}

// CommentRequest is the request body for adding a comment.
type CommentRequest struct {
	Body string `json:"body"`
}

// IssueLink represents a link between issues.
type IssueLink struct {
	Type         IssueLinkType `json:"type"`
	InwardIssue  *Issue        `json:"inwardIssue"`
	OutwardIssue *Issue        `json:"outwardIssue"`
}

// IssueLinkType represents the type of link.
// Outward reads from the issue holding the link ("blocks"), Inward the other way ("is blocked by").
type IssueLinkType struct {
	ID      string `json:"id,omitempty"`
	Name    string `json:"name"`
	Inward  string `json:"inward"`
	Outward string `json:"outward"`
}

// IssueLinkTypesResponse wraps the link types configured in Jira.
type IssueLinkTypesResponse struct {
	IssueLinkTypes []IssueLinkType `json:"issueLinkTypes"`
}

// IssueLinkRequest is the request body for creating an issue link.
type IssueLinkRequest struct {
	Type         LinkTypeRef `json:"type"`
	InwardIssue  IssueRef    `json:"inwardIssue"`
	OutwardIssue IssueRef    `json:"outwardIssue"`
}

// LinkTypeRef references a link type by name.
type LinkTypeRef struct {
	Name string `json:"name"`
}

// Resolution represents an issue resolution.
type Resolution struct {
	Name string `json:"name"`
}

// SearchResult represents the result of a JQL search.
type SearchResult struct {
	StartAt    int     `json:"startAt"`
	MaxResults int     `json:"maxResults"`
	Total      int     `json:"total"`
	Issues     []Issue `json:"issues"`
}

// IssueInput is the user-friendly YAML input format.
type IssueInput struct {
	Project     string      `yaml:"project"`
	Summary     string      `yaml:"summary"`
	Description string      `yaml:"description"`
	Type        string      `yaml:"type"`
	Labels      []string    `yaml:"labels"`
	EpicLink    string      `yaml:"epicLink"`
	EpicName    string      `yaml:"epicName"`
	Parent      string      `yaml:"parent"`
	ParentLink  string      `yaml:"parentLink"`
	Assignee    string      `yaml:"assignee"`
	Links       []LinkInput `yaml:"links"`
}

// LinkInput links the created/updated issue to another issue: "<this> <type> <issue>".
type LinkInput struct {
	Type  string `yaml:"type"`
	Issue string `yaml:"issue"`
}

// IssueCreateRequest represents the payload for creating a Jira issue.
type IssueCreateRequest struct {
	Fields IssueCreateFields `json:"fields"`
}

// IssueCreateFields contains fields for creating an issue.
type IssueCreateFields struct {
	Project     *ProjectRef `json:"project"`
	Summary     string      `json:"summary"`
	Description string      `json:"description,omitempty"`
	IssueType   *TypeRef    `json:"issuetype"`
	Labels      []string    `json:"labels,omitempty"`
	EpicLink    string      `json:"customfield_10761,omitempty"`
	EpicName    string      `json:"customfield_10764,omitempty"`
	Parent      *IssueRef   `json:"parent,omitempty"`
	ParentLink  string      `json:"customfield_13677,omitempty"`
	Assignee    *UserRef    `json:"assignee,omitempty"`
}

// IssueUpdateRequest represents the payload for updating a Jira issue.
type IssueUpdateRequest struct {
	Fields IssueUpdateFields `json:"fields"`
}

// IssueUpdateFields contains fields for updating an issue.
type IssueUpdateFields struct {
	Summary     *string   `json:"summary,omitempty"`
	Description *string   `json:"description,omitempty"`
	IssueType   *TypeRef  `json:"issuetype,omitempty"`
	Labels      *[]string `json:"labels,omitempty"`
	EpicLink    *string   `json:"customfield_10761,omitempty"`
	EpicName    *string   `json:"customfield_10764,omitempty"`
	Parent      *IssueRef `json:"parent,omitempty"`
	ParentLink  *string   `json:"customfield_13677,omitempty"`
	Assignee    *UserRef  `json:"assignee,omitempty"`
}

// ProjectRef is a reference to a project by key.
type ProjectRef struct {
	Key string `json:"key"`
}

// TypeRef is a reference to an issue type by name.
type TypeRef struct {
	Name string `json:"name"`
}

// IssueRef is a reference to an issue by key.
type IssueRef struct {
	Key string `json:"key"`
}

// UserRef is a reference to a user by username (Jira Data Center).
type UserRef struct {
	Name string `json:"name"`
}

// Transition is a workflow transition available for an issue.
type Transition struct {
	ID   string  `json:"id"`
	Name string  `json:"name"`
	To   *Status `json:"to"`
}

// TransitionsResponse wraps the transitions available for an issue.
type TransitionsResponse struct {
	Transitions []Transition `json:"transitions"`
}

// TransitionRequest is the request body for performing a transition.
type TransitionRequest struct {
	Transition TransitionRef `json:"transition"`
}

// TransitionRef references a transition by ID.
type TransitionRef struct {
	ID string `json:"id"`
}
