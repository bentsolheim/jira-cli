package formatter

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/bentsolheim/jira-cli/internal/jira"
)

// JSONFormatter outputs issues as structured JSON.
type JSONFormatter struct {
	BaseURL string
}

// agentIssue is a flattened, agent-friendly representation of a Jira issue.
type agentIssue struct {
	Key         string            `json:"key"`
	Summary     string            `json:"summary"`
	Status      string            `json:"status"`
	Priority    string            `json:"priority,omitempty"`
	Type        string            `json:"type"`
	Assignee    string            `json:"assignee,omitempty"`
	Reporter    string            `json:"reporter,omitempty"`
	Project     string            `json:"project"`
	Epic        string            `json:"epic,omitempty"`
	Labels      []string          `json:"labels,omitempty"`
	Components  []string          `json:"components,omitempty"`
	Created     string            `json:"created"`
	Updated     string            `json:"updated"`
	Resolution  string            `json:"resolution,omitempty"`
	Description string            `json:"description,omitempty"`
	Parent      string            `json:"parent,omitempty"`
	ParentLink  string            `json:"parentLink,omitempty"`
	Children    []agentChildIssue `json:"children,omitempty"`
	Links       []agentLink       `json:"links,omitempty"`
	Comments    []agentComment    `json:"comments,omitempty"`
}

type agentChildIssue struct {
	Key         string `json:"key"`
	Summary     string `json:"summary"`
	Status      string `json:"status"`
	Type        string `json:"type,omitempty"`
	Assignee    string `json:"assignee,omitempty"`
	Description string `json:"description,omitempty"`
}

type agentLink struct {
	Type     string `json:"type"`
	Relation string `json:"relation,omitempty"`
	IssueKey string `json:"issueKey"`
	Summary  string `json:"summary"`
}

type agentComment struct {
	Author  string `json:"author"`
	Created string `json:"created"`
	Body    string `json:"body"`
}

type agentSearchResult struct {
	Total  int          `json:"total"`
	Count  int          `json:"count"`
	Issues []agentIssue `json:"issues"`
}

func toAgentIssue(issue *jira.Issue) agentIssue {
	ai := agentIssue{
		Key:         issue.Key,
		Summary:     issue.Fields.Summary,
		Description: issue.Fields.Description,
		Created:     issue.Fields.Created,
		Updated:     issue.Fields.Updated,
	}

	if issue.Fields.Status != nil {
		ai.Status = issue.Fields.Status.Name
	}
	if issue.Fields.Priority != nil {
		ai.Priority = issue.Fields.Priority.Name
	}
	if issue.Fields.IssueType != nil {
		ai.Type = issue.Fields.IssueType.Name
	}
	if issue.Fields.Assignee != nil {
		ai.Assignee = issue.Fields.Assignee.DisplayName
	}
	if issue.Fields.Reporter != nil {
		ai.Reporter = issue.Fields.Reporter.DisplayName
	}
	if issue.Fields.Project != nil {
		ai.Project = issue.Fields.Project.Key
	}
	if issue.Fields.Resolution != nil {
		ai.Resolution = issue.Fields.Resolution.Name
	}
	if issue.Fields.Parent != nil {
		ai.Parent = issue.Fields.Parent.Key
	}
	if issue.Fields.EpicLink != "" {
		ai.Epic = issue.Fields.EpicLink
	}
	if issue.Fields.ParentLink != "" {
		ai.ParentLink = issue.Fields.ParentLink
	}

	ai.Labels = issue.Fields.Labels

	for _, c := range issue.Fields.Components {
		ai.Components = append(ai.Components, c.Name)
	}

	for _, sub := range issue.Fields.Subtasks {
		child := agentChildIssue{
			Key:         sub.Key,
			Summary:     sub.Fields.Summary,
			Description: sub.Fields.Description,
		}
		if sub.Fields.Status != nil {
			child.Status = sub.Fields.Status.Name
		}
		if sub.Fields.IssueType != nil {
			child.Type = sub.Fields.IssueType.Name
		}
		if sub.Fields.Assignee != nil {
			child.Assignee = sub.Fields.Assignee.DisplayName
		}
		ai.Children = append(ai.Children, child)
	}

	// Include issues belonging to this epic (fetched via separate API call)
	for _, epicChild := range issue.EpicChildren {
		child := agentChildIssue{
			Key:         epicChild.Key,
			Summary:     epicChild.Fields.Summary,
			Description: epicChild.Fields.Description,
		}
		if epicChild.Fields.Status != nil {
			child.Status = epicChild.Fields.Status.Name
		}
		if epicChild.Fields.IssueType != nil {
			child.Type = epicChild.Fields.IssueType.Name
		}
		if epicChild.Fields.Assignee != nil {
			child.Assignee = epicChild.Fields.Assignee.DisplayName
		}
		ai.Children = append(ai.Children, child)
	}

	for _, link := range issue.Fields.IssueLinks {
		// Treat "Epic" links (Issues in Epic) as children
		isEpicChild := link.Type.Name == "Epic" && link.InwardIssue != nil
		if isEpicChild {
			child := agentChildIssue{
				Key:         link.InwardIssue.Key,
				Summary:     link.InwardIssue.Fields.Summary,
				Description: link.InwardIssue.Fields.Description,
			}
			if link.InwardIssue.Fields.Status != nil {
				child.Status = link.InwardIssue.Fields.Status.Name
			}
			if link.InwardIssue.Fields.IssueType != nil {
				child.Type = link.InwardIssue.Fields.IssueType.Name
			}
			if link.InwardIssue.Fields.Assignee != nil {
				child.Assignee = link.InwardIssue.Fields.Assignee.DisplayName
			}
			ai.Children = append(ai.Children, child)
			continue
		}

		al := agentLink{Type: link.Type.Name}
		if link.OutwardIssue != nil {
			al.Relation = link.Type.Outward
			al.IssueKey = link.OutwardIssue.Key
			al.Summary = link.OutwardIssue.Fields.Summary
		} else if link.InwardIssue != nil {
			al.Relation = link.Type.Inward
			al.IssueKey = link.InwardIssue.Key
			al.Summary = link.InwardIssue.Fields.Summary
		}
		ai.Links = append(ai.Links, al)
	}

	if issue.Fields.Comment != nil {
		for _, c := range issue.Fields.Comment.Comments {
			ac := agentComment{
				Body:    c.Body,
				Created: c.Created,
			}
			if c.Author != nil {
				ac.Author = c.Author.DisplayName
			}
			ai.Comments = append(ai.Comments, ac)
		}
	}

	return ai
}

func (f *JSONFormatter) FormatIssue(w io.Writer, issue *jira.Issue) error {
	ai := toAgentIssue(issue)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(ai)
}

func (f *JSONFormatter) FormatSearchResult(w io.Writer, result *jira.SearchResult) error {
	ar := agentSearchResult{
		Total: result.Total,
		Count: len(result.Issues),
	}
	for _, issue := range result.Issues {
		ar.Issues = append(ar.Issues, toAgentIssue(&issue))
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(ar)
}

type agentCommentResult struct {
	IssueKey string `json:"issueKey"`
	ID       string `json:"id,omitempty"`
	Author   string `json:"author,omitempty"`
	Created  string `json:"created,omitempty"`
	URL      string `json:"url"`
	DryRun   bool   `json:"dryRun,omitempty"`
	Body     string `json:"body"`
}

func toAgentCommentResult(baseURL string, r *CommentResult) agentCommentResult {
	ar := agentCommentResult{
		IssueKey: r.IssueKey,
		DryRun:   r.DryRun,
	}
	if r.Comment != nil {
		ar.ID = r.Comment.ID
		ar.Created = r.Comment.Created
		ar.Body = r.Comment.Body
		if r.Comment.Author != nil {
			ar.Author = r.Comment.Author.DisplayName
		}
	}
	ar.URL = CommentURL(baseURL, r.IssueKey, ar.ID)
	return ar
}

func (f *JSONFormatter) FormatComment(w io.Writer, result *CommentResult) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(toAgentCommentResult(f.BaseURL, result))
}

type agentLinkResult struct {
	From        string `json:"from"`
	Relation    string `json:"relation"`
	To          string `json:"to"`
	Type        string `json:"type"`
	Description string `json:"description"`
	URL         string `json:"url"`
	DryRun      bool   `json:"dryRun,omitempty"`
}

func toAgentLinkResult(baseURL string, r *LinkResult) agentLinkResult {
	return agentLinkResult{
		From:        r.Link.From,
		Relation:    r.Link.Type.Outward,
		To:          r.Link.To,
		Type:        r.Link.Type.Name,
		Description: r.Link.Description(),
		URL:         fmt.Sprintf("%s/browse/%s", baseURL, r.Link.From),
		DryRun:      r.DryRun,
	}
}

func (f *JSONFormatter) FormatLink(w io.Writer, result *LinkResult) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(toAgentLinkResult(f.BaseURL, result))
}

func (f *JSONFormatter) FormatLinkTypes(w io.Writer, types []jira.IssueLinkType) error {
	if types == nil {
		types = []jira.IssueLinkType{}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(types)
}
