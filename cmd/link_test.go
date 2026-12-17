package cmd

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/bentsolheim/jira-cli/internal/jira"
)

type fakeLinkClient struct {
	created []string
}

func (f *fakeLinkClient) GetIssueLinkTypes() ([]jira.IssueLinkType, error) {
	return []jira.IssueLinkType{
		{ID: "10000", Name: "Blocks", Outward: "blocks", Inward: "is blocked by"},
		{ID: "10003", Name: "Relatert", Outward: "relates to", Inward: "relates to"},
	}, nil
}

func (f *fakeLinkClient) CreateIssueLink(typeName, from, to string) error {
	f.created = append(f.created, from+" "+typeName+" "+to)
	return nil
}

func runLinkCmd(t *testing.T, fake *fakeLinkClient, args ...string) (string, error) {
	t.Helper()
	orig := newLinkClient
	newLinkClient = func() (issueLinker, error) { return fake, nil }
	linkTypeName, linkDryRun = "", false
	t.Cleanup(func() {
		newLinkClient = orig
		linkTypeName, linkDryRun = "", false
		linkCmd.Flags().Lookup("type").Changed = false
		linkCmd.Flags().Lookup("dry-run").Changed = false
		rootCmd.SetArgs(nil)
		rootCmd.SetOut(nil)
	})
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetArgs(append([]string{"link", "--url", "https://jira.example", "-o", "json"}, args...))
	err := rootCmd.Execute()
	return out.String(), err
}

func TestLinkDryRunDoesNotCreate(t *testing.T) {
	fake := &fakeLinkClient{}
	out, err := runLinkCmd(t, fake, "A-1", "B-2", "--type", "is blocked by", "--dry-run")
	if err != nil {
		t.Fatal(err)
	}
	if len(fake.created) != 0 {
		t.Fatalf("dry run created links: %v", fake.created)
	}
	var got map[string]interface{}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out, err)
	}
	if got["dryRun"] != true || got["from"] != "B-2" || got["to"] != "A-1" || got["description"] != "B-2 blocks A-1" {
		t.Errorf("unexpected output: %s", out)
	}
}

func TestLinkCreates(t *testing.T) {
	fake := &fakeLinkClient{}
	out, err := runLinkCmd(t, fake, "KIUT-162", "SILE-6418", "--type", "relates to")
	if err != nil {
		t.Fatal(err)
	}
	if len(fake.created) != 1 || fake.created[0] != "KIUT-162 Relatert SILE-6418" {
		t.Errorf("created = %v", fake.created)
	}
	if !strings.Contains(out, `"description": "KIUT-162 relates to SILE-6418"`) || strings.Contains(out, "dryRun") {
		t.Errorf("unexpected output: %s", out)
	}
}

func TestLinkListsTypes(t *testing.T) {
	out, err := runLinkCmd(t, &fakeLinkClient{})
	if err != nil {
		t.Fatal(err)
	}
	var got []jira.IssueLinkType
	if err := json.Unmarshal([]byte(out), &got); err != nil || len(got) != 2 || got[1].Name != "Relatert" {
		t.Errorf("unexpected output %q: %v", out, err)
	}
}

func TestLinkRequiresType(t *testing.T) {
	fake := &fakeLinkClient{}
	if _, err := runLinkCmd(t, fake, "A-1", "B-2"); err == nil || !strings.Contains(err.Error(), "--type is required") {
		t.Errorf("err = %v", err)
	}
	if _, err := runLinkCmd(t, fake, "A-1"); err == nil {
		t.Error("expected error for a single argument")
	}
}

func TestLinkInputsFromYAML(t *testing.T) {
	fake := &fakeLinkClient{}
	types, _ := fake.GetIssueLinkTypes()
	inputs := []jira.LinkInput{{Type: "relates to", Issue: "SILE-6418"}, {Type: "is blocked by", Issue: "B-2"}}

	if err := validateLinkInputs(types, inputs); err != nil {
		t.Fatal(err)
	}
	if err := validateLinkInputs(types, []jira.LinkInput{{Type: "relates to"}}); err == nil || !strings.Contains(err.Error(), "links[0]: issue is required") {
		t.Errorf("err = %v", err)
	}
	if err := validateLinkInputs(types, []jira.LinkInput{{Type: "nope", Issue: "B-2"}}); err == nil || !strings.Contains(err.Error(), "links[0]") {
		t.Errorf("err = %v", err)
	}

	if err := addLinks(fake, types, "KIUT-162", inputs); err != nil {
		t.Fatal(err)
	}
	want := []string{"KIUT-162 Relatert SILE-6418", "B-2 Blocks KIUT-162"}
	if strings.Join(fake.created, "|") != strings.Join(want, "|") {
		t.Errorf("created = %v, want %v", fake.created, want)
	}
}
