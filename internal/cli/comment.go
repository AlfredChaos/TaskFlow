// [Input] Cobra 命令行参数 + Store
// [Output] comment add/list 子命令
// [Pos] CLI 层，Comment 命令组实现
package cli

import (
	"github.com/infinityflow/taskflow/internal/store"
	"github.com/spf13/cobra"
)

// NewCommentCmd 创建 comment 命令组
func NewCommentCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "comment",
		Short: "Manage comments",
	}
	cmd.AddCommand(newCommentAddCmd(), newCommentListCmd())
	return cmd
}

func newCommentAddCmd() *cobra.Command {
	var issueID, body, author string
	cmd := &cobra.Command{
		Use:   "add",
		Short: "Add a comment to an issue",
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

			resolvedAuthor := ResolveUser(author)
			cs := store.NewCommentStore(s)
			c, err := cs.Add(issue.ID, body, resolvedAuthor)
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())
			return printer.PrintJSON(c)
		},
	}
	cmd.Flags().StringVar(&issueID, "issue", "", "Issue ID or TF-N (required)")
	cmd.Flags().StringVar(&body, "body", "", "Comment body (required)")
	cmd.Flags().StringVar(&author, "author", "me", "Author")
	cmd.MarkFlagRequired("issue")
	cmd.MarkFlagRequired("body")
	return cmd
}

func newCommentListCmd() *cobra.Command {
	var issueID string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List comments for an issue",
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

			cs := store.NewCommentStore(s)
			comments, err := cs.List(issue.ID)
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())
			headers := []string{"Author", "Body", "Created"}
			var rows [][]string
			var ids []string
			for _, c := range comments {
				rows = append(rows, []string{c.Author, c.Body, c.CreatedAt.Format("01-02 15:04")})
				ids = append(ids, c.ID)
			}
			return printer.Print(comments, headers, rows, ids)
		},
	}
	cmd.Flags().StringVar(&issueID, "issue", "", "Issue ID or TF-N (required)")
	cmd.MarkFlagRequired("issue")
	return cmd
}
