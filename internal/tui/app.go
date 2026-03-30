// [Input] Store 实例
// [Output] Bubble Tea 主 Model，管理视图切换和全局状态
// [Pos] TUI 层入口，Elm 架构 Model-View-Update 主循环
package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/infinityflow/taskflow/internal/store"
)

// ViewType 当前活跃视图
type ViewType int

const (
	ViewProjects ViewType = iota
	ViewBoard
	ViewList
	ViewDetail
)

// App 主 TUI Model
type App struct {
	store       *store.Store
	activeView  ViewType
	width       int
	height      int
	projectView ProjectsModel
	boardView   BoardModel
	listView    ListView
	detailView  DetailModel
	// 当前选中的项目 ID
	currentProjectID string
	// 当前选中的 Issue ID
	currentIssueID string
}

// NewApp 创建主 TUI 应用
func NewApp(s *store.Store) *App {
	return &App{
		store:      s,
		activeView: ViewProjects,
	}
}

// Init 初始化（Bubble Tea 接口）
func (a *App) Init() tea.Cmd {
	return a.projectView.Init(a.store)
}

// Update 处理消息（Bubble Tea 接口）
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		return a, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return a, tea.Quit
		case "1":
			a.activeView = ViewProjects
			return a, a.projectView.Init(a.store)
		case "2":
			if a.currentProjectID != "" {
				a.activeView = ViewBoard
				return a, a.boardView.Init(a.store, a.currentProjectID)
			}
			return a, nil
		case "3":
			if a.currentProjectID != "" {
				a.activeView = ViewList
				return a, a.listView.Init(a.store, a.currentProjectID)
			}
			return a, nil
		case "4":
			if a.currentIssueID != "" {
				a.activeView = ViewDetail
				return a, a.detailView.Init(a.store, a.currentIssueID)
			}
			return a, nil
		}
	// 自定义消息：选中项目
	case SelectProjectMsg:
		a.currentProjectID = msg.ProjectID
		a.activeView = ViewBoard
		return a, a.boardView.Init(a.store, a.currentProjectID)
	// 自定义消息：选中 Issue
	case SelectIssueMsg:
		a.currentIssueID = msg.IssueID
		a.activeView = ViewDetail
		return a, a.detailView.Init(a.store, a.currentIssueID)
	}

	// 分发到活跃视图
	var cmd tea.Cmd
	switch a.activeView {
	case ViewProjects:
		cmd = a.projectView.Update(msg)
	case ViewBoard:
		cmd = a.boardView.Update(msg)
	case ViewList:
		cmd = a.listView.Update(msg)
	case ViewDetail:
		cmd = a.detailView.Update(msg)
	}
	return a, cmd
}

// View 渲染（Bubble Tea 接口）
func (a *App) View() string {
	header := a.renderHeader()
	footer := a.renderFooter()

	// 内容区高度 = 总高度 - header - footer - 边距
	contentHeight := a.height - 4

	var content string
	switch a.activeView {
	case ViewProjects:
		content = a.projectView.View(a.width, contentHeight)
	case ViewBoard:
		content = a.boardView.View(a.width, contentHeight)
	case ViewList:
		content = a.listView.View(a.width, contentHeight)
	case ViewDetail:
		content = a.detailView.View(a.width, contentHeight)
	}

	return lipgloss.JoinVertical(lipgloss.Left, header, content, footer)
}

func (a *App) renderHeader() string {
	tabs := []struct {
		label  string
		key    string
		active bool
	}{
		{"Projects", "1", a.activeView == ViewProjects},
		{"Board", "2", a.activeView == ViewBoard},
		{"List", "3", a.activeView == ViewList},
		{"Detail", "4", a.activeView == ViewDetail},
	}

	var parts []string
	for _, tab := range tabs {
		style := mutedStyle
		if tab.active {
			style = headerStyle
		}
		parts = append(parts, style.Render("["+tab.key+"]"+tab.label))
	}
	parts = append(parts, mutedStyle.Render("[q]Quit"))

	return lipgloss.JoinHorizontal(lipgloss.Top, parts...)
}

func (a *App) renderFooter() string {
	return footerStyle.Render("↑↓ Navigate │ Enter:Open │ /:Search │ c:Create │ ?:Help")
}

// --- 自定义消息类型 ---

// SelectProjectMsg 选中项目
type SelectProjectMsg struct{ ProjectID string }

// SelectIssueMsg 选中 Issue
type SelectIssueMsg struct{ IssueID string }

// RefreshMsg 刷新当前视图
type RefreshMsg struct{}
