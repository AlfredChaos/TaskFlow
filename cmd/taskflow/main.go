// [Input] CLI 参数、环境变量
// [Output] 启动 TUI 或执行 CLI 子命令
// [Pos] 程序入口，分发到 cli 或 tui 包
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("taskflow v0.1.0")
	os.Exit(0)
}
