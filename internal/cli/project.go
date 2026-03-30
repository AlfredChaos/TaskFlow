// [Input] Cobra 命令行参数 + Store
// [Output] project list/create/show/update/delete 子命令
// [Pos] CLI 层，Project 命令组实现
package cli

import (
	"fmt"

	"github.com/infinityflow/taskflow/internal/model"
	"github.com/infinityflow/taskflow/internal/store"
	"github.com/spf13/cobra"
)

// NewProjectCmd 创建 project 命令组
func NewProjectCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "project",
		Short: "Manage projects",
	}

	cmd.AddCommand(
		newProjectListCmd(),
		newProjectCreateCmd(),
		newProjectShowCmd(),
		newProjectUpdateCmd(),
		newProjectDeleteCmd(),
	)
	return cmd
}

func newProjectListCmd() *cobra.Command {
	var status string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List projects",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			ps := store.NewProjectStore(s)
			projects, err := ps.List(status)
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())

			var headers = []string{"ID", "Name", "Status", "Description"}
			var rows [][]string
			var ids []string
			for _, p := range projects {
				rows = append(rows, []string{p.ID[:8], p.Name, string(p.Status), p.Description})
				ids = append(ids, p.ID)
			}

			return printer.Print(projects, headers, rows, ids)
		},
	}
	cmd.Flags().StringVar(&status, "status", "", "Filter by status (active/archived)")
	return cmd
}

func newProjectCreateCmd() *cobra.Command {
	var name, desc string
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a project",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			ps := store.NewProjectStore(s)
			p, err := ps.Create(name, desc)
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())
			if printer.Format == FormatQuiet {
				printer.PrintQuiet([]string{p.ID})
				return nil
			}
			return printer.PrintJSON(p)
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "Project name (required)")
	cmd.Flags().StringVar(&desc, "desc", "", "Project description")
	cmd.MarkFlagRequired("name")
	return cmd
}

func newProjectShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <id|name>",
		Short: "Show project details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			ps := store.NewProjectStore(s)

			// 先尝试按 ID 查找，再按名称
			p, err := ps.GetByID(args[0])
			if err != nil {
				p, err = ps.GetByName(args[0])
			}
			if err != nil {
				return fmt.Errorf("project not found: %s", args[0])
			}

			printer := NewPrinter(GetOutputFormat())
			if printer.Format == FormatTable {
				printer.PrintTable(
					[]string{"Field", "Value"},
					[][]string{
						{"ID", p.ID},
						{"Name", p.Name},
						{"Description", p.Description},
						{"Status", string(p.Status)},
						{"Created", p.CreatedAt.Format("2006-01-02 15:04")},
						{"Updated", p.UpdatedAt.Format("2006-01-02 15:04")},
					},
				)
				return nil
			}
			return printer.PrintJSON(p)
		},
	}
}

func newProjectUpdateCmd() *cobra.Command {
	var name, desc, status string
	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update a project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			ps := store.NewProjectStore(s)
			params := &store.ProjectUpdateParams{}
			if cmd.Flags().Changed("name") {
				params.Name = &name
			}
			if cmd.Flags().Changed("desc") {
				params.Description = &desc
			}
			if cmd.Flags().Changed("status") {
				params.Status = &status
			}

			p, err := ps.Update(args[0], params)
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())
			return printer.PrintJSON(p)
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "New name")
	cmd.Flags().StringVar(&desc, "desc", "", "New description")
	cmd.Flags().StringVar(&status, "status", "", "New status (active/archived)")
	return cmd
}

func newProjectDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			ps := store.NewProjectStore(s)
			if err := ps.Delete(args[0]); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Project %s deleted\n", args[0])
			return nil
		},
	}
}

// projectRowFromModel 辅助函数：将 Project 转为表格行
func projectRowFromModel(p *model.Project) []string {
	return []string{p.ID[:8], p.Name, string(p.Status), p.Description}
}
