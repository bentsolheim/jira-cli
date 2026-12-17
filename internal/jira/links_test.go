package jira

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

var testLinkTypes = []IssueLinkType{
	{ID: "10000", Name: "Blocks", Outward: "blocks", Inward: "is blocked by"},
	{ID: "10003", Name: "Relatert", Outward: "relates to", Inward: "relates to"},
	{ID: "10010", Name: "Cloners", Outward: "clones", Inward: "is cloned by"},
	{ID: "10011", Name: "Kloner", Outward: "clones", Inward: "is cloned by"},
}

func TestResolveLink(t *testing.T) {
	cases := []struct {
		target, wantType, wantFrom, wantTo, wantErr string
	}{
		{target: "Blocks", wantType: "Blocks", wantFrom: "A-1", wantTo: "B-2"},
		{target: "blocks", wantType: "Blocks", wantFrom: "A-1", wantTo: "B-2"},
		{target: "is blocked by", wantType: "Blocks", wantFrom: "B-2", wantTo: "A-1"},
		{target: "Relates To", wantType: "Relatert", wantFrom: "A-1", wantTo: "B-2"},
		{target: "10003", wantType: "Relatert", wantFrom: "A-1", wantTo: "B-2"},
		{target: "Kloner", wantType: "Kloner", wantFrom: "A-1", wantTo: "B-2"},
		{target: "clones", wantErr: "matches 2 link types"},
		{target: "duplicates", wantErr: "no link type matches"},
		{target: " ", wantErr: "link type is required"},
	}
	for _, c := range cases {
		got, err := ResolveLink(testLinkTypes, c.target, "A-1", "B-2")
		if c.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Errorf("%q: err = %v, want containing %q", c.target, err, c.wantErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("%q: %v", c.target, err)
			continue
		}
		if got.Type.Name != c.wantType || got.From != c.wantFrom || got.To != c.wantTo {
			t.Errorf("%q: got %s %s->%s, want %s %s->%s", c.target, got.Type.Name, got.From, got.To, c.wantType, c.wantFrom, c.wantTo)
		}
	}

	if _, err := ResolveLink(testLinkTypes, "blocks", "A-1", "a-1"); err == nil {
		t.Error("expected error when linking an issue to itself")
	}
	if l, _ := ResolveLink(testLinkTypes, "is blocked by", "A-1", "B-2"); l.Description() != "B-2 blocks A-1" {
		t.Errorf("Description() = %q", l.Description())
	}
}

func TestCreateIssueLink(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/rest/api/2/issueLink" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		var req IssueLinkRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decoding request: %v", err)
		}
		// "A-1 blocks B-2": Jira expects the from issue as inwardIssue.
		if req.Type.Name != "Blocks" || req.InwardIssue.Key != "A-1" || req.OutwardIssue.Key != "B-2" {
			t.Errorf("unexpected request: %+v", req)
		}
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()

	if err := NewClient(srv.URL, "secret", false).CreateIssueLink("Blocks", "A-1", "B-2"); err != nil {
		t.Fatal(err)
	}
}

func TestGetIssueLinkTypes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/rest/api/2/issueLinkType" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		w.Write([]byte(`{"issueLinkTypes":[{"id":"10003","name":"Relatert","inward":"relates to","outward":"relates to","self":"x"}]}`))
	}))
	defer srv.Close()

	types, err := NewClient(srv.URL, "secret", false).GetIssueLinkTypes()
	if err != nil {
		t.Fatal(err)
	}
	if len(types) != 1 || types[0].ID != "10003" || types[0].Name != "Relatert" || types[0].Outward != "relates to" {
		t.Errorf("unexpected types: %+v", types)
	}
}
