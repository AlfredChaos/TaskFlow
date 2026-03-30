// [Input] os.Args
// [Output] Cobra 命令树根节点 + 全局 flags（--json, --quiet, --db）
// [Pos] CLI 层入口，定义根命令和全局标志
package cli

import (
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/infinityflow/taskflow/internal/store"
	"github.com/infinityflow/taskflow/internal/tui"
	"github.com/spf13/cobra"
)

var (
	flagJSON  bool
	flagQuiet bool
	flagDB    string
)

// NewRootCmd 创建根命令
func NewRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "taskflow",
		Short: "Terminal-native project management (CLI Linear)",
		Long:  "TaskFlow — a terminal-native project management tool inspired by Linear.",
	}

	// 无子命令时启动 TUI
	root.RunE = func(cmd *cobra.Command, args []string) error {
		s, err := OpenStore()
		if err != nil {
			return err
		}
		defer s.Close()

		app := tui.NewApp(s)
		p := tea.NewProgram(app, tea.WithAltScreen())
		_, err = p.Run()
		return err
	}

	root.PersistentFlags().BoolVar(&flagJSON, "json", false, "Output in JSON format")
	root.PersistentFlags().BoolVar(&flagQuiet, "quiet", false, "Output only IDs")
	root.PersistentFlags().StringVar(&flagDB, "db", "", "Database path (default: ~/.taskflow/taskflow.db)")

	// 注册子命令
	root.AddCommand(NewProjectCmd())
	root.AddCommand(NewIssueCmd())
	root.AddCommand(NewCommentCmd())
	root.AddCommand(NewLabelCmd())
	root.AddCommand(NewRelationCmd())

	return root
}

// GetOutputFormat 根据 flags 返回输出格式
func GetOutputFormat() OutputFormat {
	if flagJSON {
		return FormatJSON
	}
	if flagQuiet {
		return FormatQuiet
	}
	return FormatTable
}

// OpenStore 根据 flags 打开数据库
func OpenStore() (*store.Store, error) {
	dbPath := flagDB
	if dbPath == "" {
		dbPath = store.GetDBPath()
	}
	return store.New(dbPath)
}

// ResolveUser 解析 "me" 为实际用户名
func ResolveUser(input string) string {
	if input != "me" {
		return input
	}
	if u := os.Getenv("TASKFLOW_USER"); u != "" {
		return u
	}
	if u := os.Getenv("USER"); u != "" {
		return u
	}
	return "me"
}
