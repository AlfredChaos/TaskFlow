// [Input] Store + 当前项目 ID
// [Output] ListView，按状态分组的紧凑列表
// [Pos] TUI 层，List 列表视图
package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/infinityflow/taskflow/internal/model"
	"github.com/infinityflow/taskflow/internal/store"
)

// ListView 列表视图
type ListView struct {
	store     *store.Store
	projectID string
	issues    []*model.Issue
	cursor    int
	err       error
}

type listLoadedMsg struct {
	issues []*model.Issue
	err    error
}

// Init 初始化
func (m *ListView) Init(s *store.Store, projectID string) tea.Cmd {
	m.store = s
	m.projectID = projectID
	return func() tea.Msg {
		is := store.NewIssueStore(s)
		issues, err := is.List(&store.IssueListParams{ProjectID: projectID})
		return listLoadedMsg{issues: issues, err: err}
	}
}

// Update 处理消息
func (m *ListView) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case listLoadedMsg:
		m.issues = msg.issues
		m.err = msg.err
		m.cursor = 0
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.issues)-1 {
				m.cursor++
			}
		case "enter":
			if len(m.issues) > 0 {
				id := m.issues[m.cursor].ID
				return func() tea.Msg {
					return SelectIssueMsg{IssueID: id}
				}
			}
		}
	}
	return nil
}

// View 渲染列表
func (m *ListView) View(width, height int) string {
	if m.err != nil {
		return mutedStyle.Render(fmt.Sprintf("Error: %v", m.err))
	}
	if len(m.issues) == 0 {
		return mutedStyle.Render("No issues.")
	}

	// 按状态分组
	grouped := make(map[model.IssueStatus][]*model.Issue)
	for _, i := range m.issues {
		grouped[i.Status] = append(grouped[i.Status], i)
	}

	var lines []string
	globalIdx := 0
	for _, status := range model.AllIssueStatuses {
		issues := grouped[status]
		if len(issues) == 0 {
			continue
		}

		statusColor := StatusColors[string(status)]
		header := lipgloss.NewStyle().Bold(true).Foreground(statusColor).
			Render(fmt.Sprintf("── %s (%d) ──", status, len(issues)))
		lines = append(lines, header)

		for _, issue := range issues {
			style := normalStyle
			prefix := "  "
			if globalIdx == m.cursor {
				style = selectedStyle
				prefix = "> "
			}

			priMark := ""
			if issue.Priority <= 2 && issue.Priority > 0 {
				priColor := PriorityColors[int(issue.Priority)]
				priMark = lipgloss.NewStyle().Foreground(priColor).Render("●") + " "
			}

			assignee := ""
			if issue.Assignee != "" {
				assignee = mutedStyle.Render(" @" + issue.Assignee)
			}

			line := fmt.Sprintf("%s%s%s %s%s",
				prefix, priMark, mutedStyle.Render(issue.ShortID()), issue.Title, assignee)
			lines = append(lines, style.Render(line))
			globalIdx++
		}
		lines = append(lines, "")
	}

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}
