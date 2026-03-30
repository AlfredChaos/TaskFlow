// [Input] Cobra 命令行参数 + Store
// [Output] label create/list/add/remove 子命令
// [Pos] CLI 层，Label 命令组实现
package cli

import (
	"fmt"

	"github.com/infinityflow/taskflow/internal/store"
	"github.com/spf13/cobra"
)

// NewLabelCmd 创建 label 命令组
func NewLabelCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "label",
		Short: "Manage labels",
	}
	cmd.AddCommand(
		newLabelCreateCmd(),
		newLabelListCmd(),
		newLabelAddCmd(),
		newLabelRemoveCmd(),
	)
	return cmd
}

func newLabelCreateCmd() *cobra.Command {
	var name, color string
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a label",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			ls := store.NewLabelStore(s)
			l, err := ls.Create(name, color)
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())
			return printer.PrintJSON(l)
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "Label name (required)")
	cmd.Flags().StringVar(&color, "color", "", "Label color (hex)")
	cmd.MarkFlagRequired("name")
	return cmd
}

func newLabelListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all labels",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			ls := store.NewLabelStore(s)
			labels, err := ls.List()
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())
			headers := []string{"Name", "Color"}
			var rows [][]string
			var ids []string
			for _, l := range labels {
				rows = append(rows, []string{l.Name, l.Color})
				ids = append(ids, l.ID)
			}
			return printer.Print(labels, headers, rows, ids)
		},
	}
}

func newLabelAddCmd() *cobra.Command {
	var issueID, name string
	cmd := &cobra.Command{
		Use:   "add",
		Short: "Add a label to an issue",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			is := store.NewIssueStore(s)
			issue, err := is.Resolve(issueID)
			if err != nil {
				return err
			}

			ls := store.NewLabelStore(s)
			if err := ls.AddToIssue(issue.ID, name); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Label %q added to %s\n", name, issue.ShortID())
			return nil
		},
	}
	cmd.Flags().StringVar(&issueID, "issue", "", "Issue ID or TF-N (required)")
	cmd.Flags().StringVar(&name, "name", "", "Label name (required)")
	cmd.MarkFlagRequired("issue")
	cmd.MarkFlagRequired("name")
	return cmd
}

func newLabelRemoveCmd() *cobra.Command {
	var issueID, name string
	cmd := &cobra.Command{
		Use:   "remove",
		Short: "Remove a label from an issue",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			is := store.NewIssueStore(s)
			issue, err := is.Resolve(issueID)
			if err != nil {
				return err
			}

			ls := store.NewLabelStore(s)
			if err := ls.RemoveFromIssue(issue.ID, name); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Label %q removed from %s\n", name, issue.ShortID())
			return nil
		},
	}
	cmd.Flags().StringVar(&issueID, "issue", "", "Issue ID or TF-N (required)")
	cmd.Flags().StringVar(&name, "name", "", "Label name (required)")
	cmd.MarkFlagRequired("issue")
	cmd.MarkFlagRequired("name")
	return cmd
}
