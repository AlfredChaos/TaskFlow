// [Input] Store + 当前项目 ID
// [Output] BoardModel，水平分栏看板，按状态分5列
// [Pos] TUI 层，Board 看板视图（核心视图）
package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/infinityflow/taskflow/internal/model"
	"github.com/infinityflow/taskflow/internal/store"
)

// BoardModel 看板视图
type BoardModel struct {
	store     *store.Store
	projectID string
	columns   []boardColumn
	activeCol int // 当前焦点列
	err       error
}

type boardColumn struct {
	status model.IssueStatus
	issues []*model.Issue
	cursor int // 列内焦点行
}

type boardLoadedMsg struct {
	columns []boardColumn
	err     error
}

// Init 初始化：按状态分组加载 Issue
func (m *BoardModel) Init(s *store.Store, projectID string) tea.Cmd {
	m.store = s
	m.projectID = projectID
	return func() tea.Msg {
		is := store.NewIssueStore(s)
		var columns []boardColumn
		for _, status := range model.AllIssueStatuses {
			issues, err := is.List(&store.IssueListParams{
				ProjectID: projectID,
				Status:    string(status),
			})
			if err != nil {
				return boardLoadedMsg{err: err}
			}
			columns = append(columns, boardColumn{status: status, issues: issues})
		}
		return boardLoadedMsg{columns: columns}
	}
}

// Update 处理消息
func (m *BoardModel) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case boardLoadedMsg:
		m.columns = msg.columns
		m.err = msg.err
		m.activeCol = 0
		return nil

	case tea.KeyMsg:
		switch msg.String() {
		case "left", "h":
			if m.activeCol > 0 {
				m.activeCol--
			}
		case "right", "l":
			if m.activeCol < len(m.columns)-1 {
				m.activeCol++
			}
		case "up", "k":
			col := &m.columns[m.activeCol]
			if col.cursor > 0 {
				col.cursor--
			}
		case "down", "j":
			col := &m.columns[m.activeCol]
			if col.cursor < len(col.issues)-1 {
				col.cursor++
			}
		case "enter":
			col := m.columns[m.activeCol]
			if len(col.issues) > 0 {
				issueID := col.issues[col.cursor].ID
				return func() tea.Msg {
					return SelectIssueMsg{IssueID: issueID}
				}
			}
		case "s":
			// 状态切换：弹出合法目标选择
			return m.moveIssue()
		}
	case RefreshMsg:
		return m.Init(m.store, m.projectID)
	}
	return nil
}

// moveIssue 将当前选中 Issue 移动到下一个合法状态
func (m *BoardModel) moveIssue() tea.Cmd {
	col := m.columns[m.activeCol]
	if len(col.issues) == 0 {
		return nil
	}

	issue := col.issues[col.cursor]
	targets := issue.Status.ValidTargets()
	if len(targets) == 0 {
		return nil
	}

	// 简化：移动到第一个合法目标（后续可扩展为选择菜单）
	target := targets[0]

	return func() tea.Msg {
		is := store.NewIssueStore(m.store)
		is.Move(issue.ID, target)
		return RefreshMsg{}
	}
}

// View 渲染看板
func (m *BoardModel) View(width, height int) string {
	if m.err != nil {
		return mutedStyle.Render(fmt.Sprintf("Error: %v", m.err))
	}
	if len(m.columns) == 0 {
		return mutedStyle.Render("Loading...")
	}

	numCols := len(m.columns)
	colWidth := (width - numCols*2) / numCols
	if colWidth < 20 {
		colWidth = 20
	}

	var renderedCols []string
	for i, col := range m.columns {
		renderedCols = append(renderedCols, m.renderColumn(col, i == m.activeCol, colWidth, height-4))
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, renderedCols...)
}

func (m *BoardModel) renderColumn(col boardColumn, active bool, width, height int) string {
	// 列头
	statusColor := StatusColors[string(col.status)]
	headerText := fmt.Sprintf(" %s (%d)", col.status, len(col.issues))
	header := lipgloss.NewStyle().
		Bold(true).
		Foreground(statusColor).
		Width(width).
		Render(headerText)

	// Issue 卡片
	var cards []string
	for i, issue := range col.issues {
		style := cardStyle.Width(width - 2)
		if active && i == col.cursor {
			style = activeCardStyle.Width(width - 2)
		}

		priMark := ""
		if issue.Priority <= 2 && issue.Priority > 0 {
			priColor := PriorityColors[int(issue.Priority)]
			priMark = lipgloss.NewStyle().Foreground(priColor).Render("●") + " "
		}

		title := issue.Title
		if len(title) > width-10 {
			title = title[:width-13] + "..."
		}

		card := fmt.Sprintf("%s%s %s", priMark, mutedStyle.Render(issue.ShortID()), title)
		cards = append(cards, style.Render(card))
	}

	if len(cards) == 0 {
		cards = append(cards, mutedStyle.Width(width-2).Render("  (empty)"))
	}

	content := lipgloss.JoinVertical(lipgloss.Left, cards...)

	// 列容器
	borderColor := colorMuted
	if active {
		borderColor = statusColor
	}

	return columnStyle.
		BorderForeground(borderColor).
		Width(width).
		Height(height).
		Render(lipgloss.JoinVertical(lipgloss.Left,
			header,
			strings.Repeat("─", width-2),
			content,
		))
}
