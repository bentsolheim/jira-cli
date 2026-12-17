package cmd

import (
	"fmt"
	"strings"

	"github.com/bentsolheim/jira-cli/internal/formatter"
	"github.com/bentsolheim/jira-cli/internal/jira"
	"github.com/bentsolheim/jira-cli/internal/keychain"
	"github.com/spf13/cobra"
)

var (
	linkTypeName string
	linkDryRun   bool
)

type issueLinker interface {
	GetIssueLinkTypes() ([]jira.IssueLinkType, error)
	CreateIssueLink(typeName, from, to string) error
}

// newLinkClient is a variable so tests can substitute a fake client.
var newLinkClient = func() (issueLinker, error) {
	token, err := keychain.GetPAT(jiraURL)
	if err != nil {
		return nil, err
	}
	return jira.NewClient(jiraURL, token, verbose), nil
}

var linkCmd = &cobra.Command{
	Use:   "link [FROM TO --type TYPE]",
	Short: "List link types or link two Jira issues",
	Long: `Without arguments, list the issue link types configured in Jira (read-only).
Names are instance-specific and may be localized, so list them first.

With FROM TO --type TYPE, create a link that reads "FROM <TYPE> TO".
TYPE matches a link type ID, name, outward description or inward description
(case-insensitive, in that order). Using an inward description reverses the
stored direction, so these two are equivalent:
  jira link A-1 B-2 --type "blocks"
  jira link B-2 A-1 --type "is blocked by"
Using the type name (e.g. "Blocks") reads with the outward description.
The output shows the resulting sentence, e.g. "A-1 blocks B-2".
--dry-run resolves the type and direction without creating the link.

Examples:
  jira link
  jira link KIUT-162 SILE-6418 --type "relates to" --dry-run
  jira link KIUT-162 SILE-6418 --type Relatert -o json`,
	Args: func(cmd *cobra.Command, args []string) error {
		if len(args) != 0 && len(args) != 2 {
			return fmt.Errorf("expected no arguments (list link types) or FROM TO, got %d", len(args))
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		f, err := formatter.New(outputFormat, jiraURL)
		if err != nil {
			return err
		}
		if len(args) == 2 && strings.TrimSpace(linkTypeName) == "" {
			return fmt.Errorf("--type is required; run 'jira link' to list link types")
		}

		client, err := newLinkClient()
		if err != nil {
			return err
		}
		types, err := client.GetIssueLinkTypes()
		if err != nil {
			return fmt.Errorf("getting link types: %w", err)
		}

		out := cmd.OutOrStdout()
		if len(args) == 0 {
			return f.FormatLinkTypes(out, types)
		}

		link, err := jira.ResolveLink(types, linkTypeName, args[0], args[1])
		if err != nil {
			return err
		}
		if !linkDryRun {
			if err := client.CreateIssueLink(link.Type.Name, link.From, link.To); err != nil {
				return fmt.Errorf("linking %s: %w", link.Description(), err)
			}
		}
		return f.FormatLink(out, &formatter.LinkResult{Link: link, DryRun: linkDryRun})
	},
}

// validateLinkInputs checks YAML links against the available link types before anything is changed.
func validateLinkInputs(types []jira.IssueLinkType, inputs []jira.LinkInput) error {
	for i, in := range inputs {
		if strings.TrimSpace(in.Issue) == "" {
			return fmt.Errorf("links[%d]: issue is required", i)
		}
		if _, _, err := jira.FindLinkType(types, in.Type); err != nil {
			return fmt.Errorf("links[%d]: %w", i, err)
		}
	}
	return nil
}

// addLinks creates the YAML links from key, one request at a time.
func addLinks(client issueLinker, types []jira.IssueLinkType, key string, inputs []jira.LinkInput) error {
	for i, in := range inputs {
		link, err := jira.ResolveLink(types, in.Type, key, in.Issue)
		if err != nil {
			return fmt.Errorf("links[%d]: %w", i, err)
		}
		if err := client.CreateIssueLink(link.Type.Name, link.From, link.To); err != nil {
			return fmt.Errorf("links[%d]: linking %s: %w", i, link.Description(), err)
		}
	}
	return nil
}

func init() {
	linkCmd.Flags().StringVarP(&linkTypeName, "type", "t", "", "Link type: ID, name, outward or inward description")
	linkCmd.Flags().BoolVar(&linkDryRun, "dry-run", false, "Resolve type and direction without creating the link")
	rootCmd.AddCommand(linkCmd)
}
