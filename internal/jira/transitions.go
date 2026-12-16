package jira

import (
	"fmt"
	"net/url"
	"strings"
)

// GetTransitions returns the transitions currently available for an issue.
func (c *Client) GetTransitions(key string) ([]Transition, error) {
	path := fmt.Sprintf("/rest/api/2/issue/%s/transitions", url.PathEscape(key))
	var resp TransitionsResponse
	if err := c.do("GET", path, &resp); err != nil {
		return nil, err
	}
	return resp.Transitions, nil
}

// DoTransition performs the transition with the given ID on an issue.
func (c *Client) DoTransition(key, transitionID string) error {
	path := fmt.Sprintf("/rest/api/2/issue/%s/transitions", url.PathEscape(key))
	return c.doWithBody("POST", path, &TransitionRequest{Transition: TransitionRef{ID: transitionID}}, nil)
}

// FindTransition picks the transition matching target, compared case-insensitively
// against the transition ID, the transition name and the target status name.
// It fails when no transition matches or when several lead to different statuses.
func FindTransition(transitions []Transition, target string) (*Transition, error) {
	t := strings.TrimSpace(target)
	var byID, byName, byStatus []Transition
	for _, tr := range transitions {
		switch {
		case tr.ID == t:
			byID = append(byID, tr)
		case strings.EqualFold(tr.Name, t):
			byName = append(byName, tr)
		case tr.To != nil && strings.EqualFold(tr.To.Name, t):
			byStatus = append(byStatus, tr)
		}
	}
	for _, group := range [][]Transition{byID, byName, byStatus} {
		if len(group) == 1 {
			return &group[0], nil
		}
		if len(group) > 1 {
			return nil, fmt.Errorf("%q matches %d transitions; use the transition ID (%s)", target, len(group), describeTransitions(group))
		}
	}
	return nil, fmt.Errorf("no transition matches %q; available: %s", target, describeTransitions(transitions))
}

func describeTransitions(transitions []Transition) string {
	if len(transitions) == 0 {
		return "none"
	}
	parts := make([]string, 0, len(transitions))
	for _, tr := range transitions {
		to := ""
		if tr.To != nil {
			to = tr.To.Name
		}
		parts = append(parts, fmt.Sprintf("%s %q -> %q", tr.ID, tr.Name, to))
	}
	return strings.Join(parts, ", ")
}
