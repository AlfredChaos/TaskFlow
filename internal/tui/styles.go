// [Input] 无外部依赖
// [Output] 全局 Lip Gloss 样式常量，供所有 TUI 视图使用
// [Pos] TUI 层，统一视觉风格定义
package tui

import "github.com/charmbracelet/lipgloss"

var (
	// 颜色
	colorPrimary   = lipgloss.Color("#7C3AED") // 紫色，类似 Linear
	colorSecondary = lipgloss.Color("#6366F1")
	colorSuccess   = lipgloss.Color("#10B981")
	colorWarning   = lipgloss.Color("#F59E0B")
	colorDanger    = lipgloss.Color("#EF4444")
	colorMuted     = lipgloss.Color("#6B7280")
	colorBg        = lipgloss.Color("#1F2937")
	colorFg        = lipgloss.Color("#F9FAFB")

	// 状态颜色映射
	StatusColors = map[string]lipgloss.Color{
		"backlog":     lipgloss.Color("#6B7280"),
		"todo":        lipgloss.Color("#3B82F6"),
		"in_progress": lipgloss.Color("#F59E0B"),
		"done":        lipgloss.Color("#10B981"),
		"canceled":    lipgloss.Color("#EF4444"),
	}

	// 优先级颜色映射
	PriorityColors = map[int]lipgloss.Color{
		0: lipgloss.Color("#6B7280"), // None
		1: lipgloss.Color("#EF4444"), // Urgent
		2: lipgloss.Color("#F59E0B"), // High
		3: lipgloss.Color("#3B82F6"), // Normal
		4: lipgloss.Color("#6B7280"), // Low
	}

	// 基础样式
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorPrimary).
			MarginBottom(1)

	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorFg).
			Background(colorPrimary).
			Padding(0, 1)

	footerStyle = lipgloss.NewStyle().
			Foreground(colorMuted).
			MarginTop(1)

	selectedStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorFg).
			Background(colorSecondary)

	normalStyle = lipgloss.NewStyle().
			Foreground(colorFg)

	mutedStyle = lipgloss.NewStyle().
			Foreground(colorMuted)

	// 看板列样式
	columnStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(0, 1).
			MarginRight(1)

	// Issue 卡片样式
	cardStyle = lipgloss.NewStyle().
			Padding(0, 1).
			MarginBottom(0)

	activeCardStyle = lipgloss.NewStyle().
			Padding(0, 1).
			MarginBottom(0).
			Bold(true).
			Background(lipgloss.Color("#374151"))
)
