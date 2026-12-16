package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/bentsolheim/jira-cli/internal/formatter"
	"github.com/bentsolheim/jira-cli/internal/jira"
	"github.com/bentsolheim/jira-cli/internal/keychain"
	"github.com/spf13/cobra"
)

var transitionDryRun bool

var transitionCmd = &cobra.Command{
	Use:   "transition KEY [TARGET]",
	Short: "List or perform workflow transitions on a Jira issue",
	Long: `Without TARGET, list the transitions currently available for the issue (read-only).

With TARGET, perform the transition whose ID, name or target status matches TARGET
(case-insensitive). If several transitions lead to the same status, use the ID.
--dry-run shows which transition would be used without performing it.

Examples:
  jira transition KIUT-151
  jira transition KIUT-151 "I gang" --dry-run
  jira transition KIUT-151 "I gang" -o json`,
	Args: cobra.RangeArgs(1, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		key := strings.TrimSpace(args[0])

		token, err := keychain.GetPAT(jiraURL)
		if err != nil {
			return err
		}
		client := jira.NewClient(jiraURL, token, verbose)

		transitions, err := client.GetTransitions(key)
		if err != nil {
			return fmt.Errorf("getting transitions: %w", err)
		}

		out := cmd.OutOrStdout()
		if len(args) == 1 {
			for _, tr := range transitions {
				to := ""
				if tr.To != nil {
					to = tr.To.Name
				}
				fmt.Fprintf(out, "%s\t%s\t-> %s\n", tr.ID, tr.Name, to)
			}
			return nil
		}

		tr, err := jira.FindTransition(transitions, args[1])
		if err != nil {
			return err
		}
		if transitionDryRun {
			to := ""
			if tr.To != nil {
				to = tr.To.Name
			}
			fmt.Fprintf(out, "Would perform transition %s %q on %s -> %s\n", tr.ID, tr.Name, key, to)
			return nil
		}

		if err := client.DoTransition(key, tr.ID); err != nil {
			return fmt.Errorf("performing transition: %w", err)
		}

		issue, err := client.GetIssue(key)
		if err != nil {
			return err
		}
		f, err := formatter.New(outputFormat, jiraURL)
		if err != nil {
			return err
		}
		return f.FormatIssue(os.Stdout, issue)
	},
}

func init() {
	transitionCmd.Flags().BoolVar(&transitionDryRun, "dry-run", false, "Show the transition that would be performed, without performing it")
	rootCmd.AddCommand(transitionCmd)
}
