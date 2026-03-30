// [Input] CLI 参数、环境变量
// [Output] 启动 TUI 或执行 CLI 子命令
// [Pos] 程序入口，分发到 cli 或 tui 包
package main

import (
	"fmt"
	"os"

	"github.com/infinityflow/taskflow/internal/cli"
)

func main() {
	root := cli.NewRootCmd()
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
