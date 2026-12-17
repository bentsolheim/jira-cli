package jira

import (
	"fmt"
	"strings"
)

// GetIssueLinkTypes returns the issue link types configured in the Jira instance.
func (c *Client) GetIssueLinkTypes() ([]IssueLinkType, error) {
	var resp IssueLinkTypesResponse
	if err := c.do("GET", "/rest/api/2/issueLinkType", &resp); err != nil {
		return nil, err
	}
	return resp.IssueLinkTypes, nil
}

// CreateIssueLink creates a link of the given type reading "from <outward> to",
// e.g. type Blocks: "from blocks to".
func (c *Client) CreateIssueLink(typeName, from, to string) error {
	// The POST body is counter-intuitive: inwardIssue is the issue the link goes
	// from (it gets the outward description), outwardIssue the issue it goes to.
	req := &IssueLinkRequest{
		Type:         LinkTypeRef{Name: typeName},
		InwardIssue:  IssueRef{Key: from},
		OutwardIssue: IssueRef{Key: to},
	}
	return c.doWithBody("POST", "/rest/api/2/issueLink", req, nil)
}

// Link is a resolved link reading "From <Type.Outward> To".
type Link struct {
	Type IssueLinkType
	From string
	To   string
}

// Description returns the link as a sentence, e.g. "A-1 blocks B-2".
func (l Link) Description() string {
	return fmt.Sprintf("%s %s %s", l.From, l.Type.Outward, l.To)
}

// FindLinkType picks the link type matching target, compared case-insensitively
// against the ID, the name, the outward and the inward description, in that order.
// reversed is true when target matched only the inward description, meaning
// "a <target> b" must be stored as "b <outward> a".
func FindLinkType(types []IssueLinkType, target string) (t IssueLinkType, reversed bool, err error) {
	s := strings.TrimSpace(target)
	if s == "" {
		return IssueLinkType{}, false, fmt.Errorf("link type is required; available: %s", describeLinkTypes(types))
	}
	matchers := []func(IssueLinkType) bool{
		func(lt IssueLinkType) bool { return lt.ID == s },
		func(lt IssueLinkType) bool { return strings.EqualFold(lt.Name, s) },
		func(lt IssueLinkType) bool { return strings.EqualFold(lt.Outward, s) },
		func(lt IssueLinkType) bool { return strings.EqualFold(lt.Inward, s) },
	}
	for i, match := range matchers {
		var found []IssueLinkType
		for _, lt := range types {
			if match(lt) {
				found = append(found, lt)
			}
		}
		if len(found) == 1 {
			return found[0], i == 3, nil
		}
		if len(found) > 1 {
			return IssueLinkType{}, false, fmt.Errorf("%q matches %d link types; use the type name or ID (%s)", target, len(found), describeLinkTypes(found))
		}
	}
	return IssueLinkType{}, false, fmt.Errorf("no link type matches %q; available: %s", target, describeLinkTypes(types))
}

// ResolveLink resolves "a <target> b" into a Link with the direction Jira stores.
func ResolveLink(types []IssueLinkType, target, a, b string) (*Link, error) {
	a, b = strings.TrimSpace(a), strings.TrimSpace(b)
	if a == "" || b == "" {
		return nil, fmt.Errorf("both issue keys are required")
	}
	if strings.EqualFold(a, b) {
		return nil, fmt.Errorf("cannot link %s to itself", a)
	}
	t, reversed, err := FindLinkType(types, target)
	if err != nil {
		return nil, err
	}
	if reversed {
		a, b = b, a
	}
	return &Link{Type: t, From: a, To: b}, nil
}

func describeLinkTypes(types []IssueLinkType) string {
	if len(types) == 0 {
		return "none"
	}
	parts := make([]string, 0, len(types))
	for _, lt := range types {
		parts = append(parts, fmt.Sprintf("%s %q (%q / %q)", lt.ID, lt.Name, lt.Outward, lt.Inward))
	}
	return strings.Join(parts, ", ")
}
