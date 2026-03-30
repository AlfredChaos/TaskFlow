// [Input] Cobra 命令行参数 + Store
// [Output] relation add/list/remove 子命令
// [Pos] CLI 层，Relation 命令组实现
package cli

import (
	"fmt"

	"github.com/infinityflow/taskflow/internal/model"
	"github.com/infinityflow/taskflow/internal/store"
	"github.com/spf13/cobra"
)

// NewRelationCmd 创建 relation 命令组
func NewRelationCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "relation",
		Short: "Manage issue relations",
	}
	cmd.AddCommand(
		newRelationAddCmd(),
		newRelationListCmd(),
		newRelationRemoveCmd(),
	)
	return cmd
}

func newRelationAddCmd() *cobra.Command {
	var source, target, relType string
	cmd := &cobra.Command{
		Use:   "add",
		Short: "Add a relation between issues",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			is := store.NewIssueStore(s)
			srcIssue, err := is.Resolve(source)
			if err != nil {
				return fmt.Errorf("source issue: %w", err)
			}
			tgtIssue, err := is.Resolve(target)
			if err != nil {
				return fmt.Errorf("target issue: %w", err)
			}

			rt, err := model.ParseRelationType(relType)
			if err != nil {
				return err
			}

			rs := store.NewRelationStore(s)
			rel, err := rs.Add(srcIssue.ID, tgtIssue.ID, rt)
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())
			return printer.PrintJSON(rel)
		},
	}
	cmd.Flags().StringVar(&source, "source", "", "Source issue (ID or TF-N, required)")
	cmd.Flags().StringVar(&target, "target", "", "Target issue (ID or TF-N, required)")
	cmd.Flags().StringVar(&relType, "type", "", "Relation type: blocks/related/duplicate (required)")
	cmd.MarkFlagRequired("source")
	cmd.MarkFlagRequired("target")
	cmd.MarkFlagRequired("type")
	return cmd
}

func newRelationListCmd() *cobra.Command {
	var issueID string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List relations for an issue",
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

			rs := store.NewRelationStore(s)
			relations, err := rs.List(issue.ID)
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())
			headers := []string{"ID", "Source", "Target", "Type"}
			var rows [][]string
			var ids []string
			for _, r := range relations {
				// 将 UUID 解析为短 ID
				srcShort := r.SourceID[:8]
				tgtShort := r.TargetID[:8]
				if src, err := is.GetByID(r.SourceID); err == nil {
					srcShort = src.ShortID()
				}
				if tgt, err := is.GetByID(r.TargetID); err == nil {
					tgtShort = tgt.ShortID()
				}
				rows = append(rows, []string{r.ID[:8], srcShort, tgtShort, string(r.Type)})
				ids = append(ids, r.ID)
			}
			return printer.Print(relations, headers, rows, ids)
		},
	}
	cmd.Flags().StringVar(&issueID, "issue", "", "Issue ID or TF-N (required)")
	cmd.MarkFlagRequired("issue")
	return cmd
}

func newRelationRemoveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "remove <relation-id>",
		Short: "Remove a relation",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			rs := store.NewRelationStore(s)
			if err := rs.Remove(args[0]); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Relation %s removed\n", args[0])
			return nil
		},
	}
}
