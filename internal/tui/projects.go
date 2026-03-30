// [Input] Store（加载项目列表）
// [Output] ProjectsModel，显示项目列表，支持选中进入看板
// [Pos] TUI 层，Projects 列表视图
package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/infinityflow/taskflow/internal/model"
	"github.com/infinityflow/taskflow/internal/store"
)

// ProjectsModel 项目列表视图
type ProjectsModel struct {
	store    *store.Store
	projects []*model.Project
	cursor   int
	err      error
}

type projectsLoadedMsg struct {
	projects []*model.Project
	err      error
}

// Init 初始化：加载项目列表
func (m *ProjectsModel) Init(s *store.Store) tea.Cmd {
	m.store = s
	return func() tea.Msg {
		ps := store.NewProjectStore(s)
		projects, err := ps.List("")
		return projectsLoadedMsg{projects: projects, err: err}
	}
}

// Update 处理消息
func (m *ProjectsModel) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case projectsLoadedMsg:
		m.projects = msg.projects
		m.err = msg.err
		m.cursor = 0
		return nil

	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.projects)-1 {
				m.cursor++
			}
		case "enter":
			if len(m.projects) > 0 {
				return func() tea.Msg {
					return SelectProjectMsg{ProjectID: m.projects[m.cursor].ID}
				}
			}
		}
	}
	return nil
}

// View 渲染项目列表
func (m *ProjectsModel) View(width, height int) string {
	if m.err != nil {
		return mutedStyle.Render(fmt.Sprintf("Error: %v", m.err))
	}
	if len(m.projects) == 0 {
		return mutedStyle.Render("No projects. Press 'c' to create one.")
	}

	var rows []string
	for i, p := range m.projects {
		style := normalStyle
		prefix := "  "
		if i == m.cursor {
			style = selectedStyle
			prefix = "> "
		}

		statusColor, ok := StatusColors[string(p.Status)]
		if !ok {
			statusColor = colorMuted
		}
		statusBadge := lipgloss.NewStyle().Foreground(statusColor).Render(string(p.Status))

		line := fmt.Sprintf("%s%-30s %s  %s", prefix, p.Name, statusBadge, p.Description)
		rows = append(rows, style.Render(line))
	}

	title := titleStyle.Render("Projects")
	content := lipgloss.JoinVertical(lipgloss.Left, rows...)
	return lipgloss.JoinVertical(lipgloss.Left, title, content)
}
