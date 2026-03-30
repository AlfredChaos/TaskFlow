// [Input] 数据模型切片/单体 + 输出格式标志
// [Output] 格式化的终端输出（JSON/Table/Quiet）
// [Pos] CLI 层，统一输出格式化，支持 Agent（JSON）和人类（Table）
package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/olekukonko/tablewriter"
)

// OutputFormat 输出格式
type OutputFormat string

const (
	FormatTable OutputFormat = "table"
	FormatJSON  OutputFormat = "json"
	FormatQuiet OutputFormat = "quiet"
)

// Printer 输出打印器
type Printer struct {
	Format OutputFormat
	Writer io.Writer
}

// NewPrinter 创建 Printer（默认输出到 stdout）
func NewPrinter(format OutputFormat) *Printer {
	return &Printer{Format: format, Writer: os.Stdout}
}

// PrintJSON 输出 JSON 格式
func (p *Printer) PrintJSON(v any) error {
	enc := json.NewEncoder(p.Writer)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// PrintTable 输出表格格式
func (p *Printer) PrintTable(headers []string, rows [][]string) {
	table := tablewriter.NewWriter(p.Writer)
	table.SetHeader(headers)
	table.SetBorder(false)
	table.SetColumnSeparator("│")
	table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	table.AppendBulk(rows)
	table.Render()
}

// PrintQuiet 仅输出 ID（每行一个）
func (p *Printer) PrintQuiet(ids []string) {
	fmt.Fprintln(p.Writer, strings.Join(ids, "\n"))
}

// Print 根据格式分发输出
func (p *Printer) Print(jsonData any, headers []string, rows [][]string, ids []string) error {
	switch p.Format {
	case FormatJSON:
		return p.PrintJSON(jsonData)
	case FormatQuiet:
		p.PrintQuiet(ids)
		return nil
	default:
		p.PrintTable(headers, rows)
		return nil
	}
}
