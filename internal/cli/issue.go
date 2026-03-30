// [Input] Cobra 命令行参数 + Store
// [Output] issue list/create/show/update/move/delete 子命令
// [Pos] CLI 层，Issue 命令组实现
package cli

import (
	"fmt"
	"time"

	"github.com/infinityflow/taskflow/internal/model"
	"github.com/infinityflow/taskflow/internal/store"
	"github.com/spf13/cobra"
)

// NewIssueCmd 创建 issue 命令组
func NewIssueCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "issue",
		Short: "Manage issues",
	}

	cmd.AddCommand(
		newIssueListCmd(),
		newIssueCreateCmd(),
		newIssueShowCmd(),
		newIssueUpdateCmd(),
		newIssueMoveCmd(),
		newIssueDeleteCmd(),
	)
	return cmd
}

func newIssueListCmd() *cobra.Command {
	var project, status, assignee, priority, label string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List issues",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			// 解析 project ID（支持名称查找）
			projectID := project
			if projectID != "" {
				ps := store.NewProjectStore(s)
				p, err := ps.GetByID(projectID)
				if err != nil {
					p, err = ps.GetByName(projectID)
				}
				if err != nil {
					return fmt.Errorf("project not found: %s", projectID)
				}
				projectID = p.ID
			}

			is := store.NewIssueStore(s)
			resolvedAssignee := assignee
			if resolvedAssignee == "me" {
				resolvedAssignee = ResolveUser("me")
			}

			issues, err := is.List(&store.IssueListParams{
				ProjectID: projectID,
				Status:    status,
				Assignee:  resolvedAssignee,
				Priority:  priority,
				Label:     label,
			})
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())

			headers := []string{"ID", "Title", "Status", "Priority", "Assignee"}
			var rows [][]string
			var ids []string
			for _, i := range issues {
				rows = append(rows, []string{
					i.ShortID(), i.Title, string(i.Status), i.Priority.String(), i.Assignee,
				})
				ids = append(ids, i.ShortID())
			}

			return printer.Print(issues, headers, rows, ids)
		},
	}
	cmd.Flags().StringVar(&project, "project", "", "Filter by project (ID or name)")
	cmd.Flags().StringVar(&status, "status", "", "Filter by status")
	cmd.Flags().StringVar(&assignee, "assignee", "", "Filter by assignee (use 'me' for self)")
	cmd.Flags().StringVar(&priority, "priority", "", "Filter by priority")
	cmd.Flags().StringVar(&label, "label", "", "Filter by label")
	return cmd
}

func newIssueCreateCmd() *cobra.Command {
	var project, title, desc, priorityStr, assignee, parent, dueStr string
	var estimate int
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create an issue",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			// 解析项目
			ps := store.NewProjectStore(s)
			p, err := ps.GetByID(project)
			if err != nil {
				p, err = ps.GetByName(project)
			}
			if err != nil {
				return fmt.Errorf("project not found: %s", project)
			}

			// 解析优先级
			pri := model.PriorityNormal
			if cmd.Flags().Changed("priority") {
				pri, err = model.ParsePriority(priorityStr)
				if err != nil {
					return err
				}
			}

			// 解析 assignee
			resolvedAssignee := ""
			if cmd.Flags().Changed("assignee") {
				resolvedAssignee = ResolveUser(assignee)
			}

			// 解析父 Issue
			var parentID *string
			if cmd.Flags().Changed("parent") {
				is := store.NewIssueStore(s)
				parentIssue, err := is.Resolve(parent)
				if err != nil {
					return fmt.Errorf("parent issue not found: %s", parent)
				}
				parentID = &parentIssue.ID
			}

			// 解析截止日期
			var dueDate *time.Time
			if cmd.Flags().Changed("due") {
				t, err := time.Parse("2006-01-02", dueStr)
				if err != nil {
					return fmt.Errorf("invalid date format: %s (expected YYYY-MM-DD)", dueStr)
				}
				dueDate = &t
			}

			// 解析预估
			var est *int
			if cmd.Flags().Changed("estimate") {
				est = &estimate
			}

			is := store.NewIssueStore(s)
			issue, err := is.Create(&store.IssueCreateParams{
				ProjectID:   p.ID,
				Title:       title,
				Description: desc,
				Priority:    pri,
				Assignee:    resolvedAssignee,
				ParentID:    parentID,
				DueDate:     dueDate,
				Estimate:    est,
			})
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())
			if printer.Format == FormatQuiet {
				printer.PrintQuiet([]string{issue.ShortID()})
				return nil
			}
			return printer.PrintJSON(issue)
		},
	}
	cmd.Flags().StringVar(&project, "project", "", "Project (ID or name, required)")
	cmd.Flags().StringVar(&title, "title", "", "Issue title (required)")
	cmd.Flags().StringVar(&desc, "desc", "", "Issue description")
	cmd.Flags().StringVar(&priorityStr, "priority", "", "Priority (urgent/high/normal/low)")
	cmd.Flags().StringVar(&assignee, "assignee", "", "Assignee (use 'me' for self)")
	cmd.Flags().StringVar(&parent, "parent", "", "Parent issue (ID or TF-N)")
	cmd.Flags().StringVar(&dueStr, "due", "", "Due date (YYYY-MM-DD)")
	cmd.Flags().IntVar(&estimate, "estimate", 0, "Estimate (hours)")
	cmd.MarkFlagRequired("project")
	cmd.MarkFlagRequired("title")
	return cmd
}

func newIssueShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <id>",
		Short: "Show issue details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			is := store.NewIssueStore(s)
			issue, err := is.Resolve(args[0])
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())
			if printer.Format == FormatTable {
				rows := [][]string{
					{"ID", issue.ShortID()},
					{"UUID", issue.ID},
					{"Title", issue.Title},
					{"Status", string(issue.Status)},
					{"Priority", issue.Priority.String()},
					{"Assignee", issue.Assignee},
					{"Description", issue.Description},
				}
				if issue.DueDate != nil {
					rows = append(rows, []string{"Due Date", issue.DueDate.Format("2006-01-02")})
				}
				if issue.Estimate != nil {
					rows = append(rows, []string{"Estimate", fmt.Sprintf("%dh", *issue.Estimate)})
				}
				if issue.ParentID != nil {
					parentIssue, err := is.GetByID(*issue.ParentID)
					if err == nil {
						rows = append(rows, []string{"Parent", parentIssue.ShortID()})
					}
				}
				rows = append(rows, []string{"Created", issue.CreatedAt.Format("2006-01-02 15:04")})
				rows = append(rows, []string{"Updated", issue.UpdatedAt.Format("2006-01-02 15:04")})

				printer.PrintTable([]string{"Field", "Value"}, rows)
				return nil
			}
			return printer.PrintJSON(issue)
		},
	}
}

func newIssueUpdateCmd() *cobra.Command {
	var title, desc, priorityStr, assignee, dueStr string
	var estimate int
	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update an issue (use 'move' for status changes)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			is := store.NewIssueStore(s)
			issue, err := is.Resolve(args[0])
			if err != nil {
				return err
			}

			params := &store.IssueUpdateParams{}
			if cmd.Flags().Changed("title") {
				params.Title = &title
			}
			if cmd.Flags().Changed("desc") {
				params.Description = &desc
			}
			if cmd.Flags().Changed("priority") {
				p, err := model.ParsePriority(priorityStr)
				if err != nil {
					return err
				}
				params.Priority = &p
			}
			if cmd.Flags().Changed("assignee") {
				resolved := ResolveUser(assignee)
				params.Assignee = &resolved
			}
			if cmd.Flags().Changed("due") {
				t, err := time.Parse("2006-01-02", dueStr)
				if err != nil {
					return fmt.Errorf("invalid date format: %s", dueStr)
				}
				params.DueDate = &t
			}
			if cmd.Flags().Changed("estimate") {
				params.Estimate = &estimate
			}

			updated, err := is.Update(issue.ID, params)
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())
			return printer.PrintJSON(updated)
		},
	}
	cmd.Flags().StringVar(&title, "title", "", "New title")
	cmd.Flags().StringVar(&desc, "desc", "", "New description")
	cmd.Flags().StringVar(&priorityStr, "priority", "", "New priority")
	cmd.Flags().StringVar(&assignee, "assignee", "", "New assignee")
	cmd.Flags().StringVar(&dueStr, "due", "", "New due date (YYYY-MM-DD)")
	cmd.Flags().IntVar(&estimate, "estimate", 0, "New estimate (hours)")
	return cmd
}

func newIssueMoveCmd() *cobra.Command {
	var status string
	cmd := &cobra.Command{
		Use:   "move <id>",
		Short: "Move issue to a new status (with state machine validation)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			is := store.NewIssueStore(s)
			issue, err := is.Resolve(args[0])
			if err != nil {
				return err
			}

			target, err := model.ParseIssueStatus(status)
			if err != nil {
				return err
			}

			updated, err := is.Move(issue.ID, target)
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())
			return printer.PrintJSON(updated)
		},
	}
	cmd.Flags().StringVar(&status, "status", "", "Target status (required)")
	cmd.MarkFlagRequired("status")
	return cmd
}

func newIssueDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete an issue",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			is := store.NewIssueStore(s)
			issue, err := is.Resolve(args[0])
			if err != nil {
				return err
			}

			if err := is.Delete(issue.ID); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Issue %s deleted\n", issue.ShortID())
			return nil
		},
	}
}
