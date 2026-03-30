// [Input] Store + Issue ID
// [Output] DetailModel，显示 Issue 完整详情
// [Pos] TUI 层，Issue 详情视图
package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/infinityflow/taskflow/internal/model"
	"github.com/infinityflow/taskflow/internal/store"
)

// DetailModel 详情视图
type DetailModel struct {
	store    *store.Store
	issue    *model.Issue
	children []*model.Issue
	comments []*model.Comment
	labels   []*model.Label
	err      error
}

type detailLoadedMsg struct {
	issue    *model.Issue
	children []*model.Issue
	comments []*model.Comment
	labels   []*model.Label
	err      error
}

// Init 初始化
func (m *DetailModel) Init(s *store.Store, issueID string) tea.Cmd {
	m.store = s
	return func() tea.Msg {
		is := store.NewIssueStore(s)
		issue, err := is.GetByID(issueID)
		if err != nil {
			return detailLoadedMsg{err: err}
		}

		children, _ := is.List(&store.IssueListParams{
			ProjectID: issue.ProjectID,
			ParentID:  &issueID,
		})

		cs := store.NewCommentStore(s)
		comments, _ := cs.List(issueID)

		ls := store.NewLabelStore(s)
		labels, _ := ls.ListForIssue(issueID)

		return detailLoadedMsg{
			issue:    issue,
			children: children,
			comments: comments,
			labels:   labels,
		}
	}
}

// Update 处理消息
func (m *DetailModel) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case detailLoadedMsg:
		m.issue = msg.issue
		m.children = msg.children
		m.comments = msg.comments
		m.labels = msg.labels
		m.err = msg.err
	}
	return nil
}

// View 渲染详情
func (m *DetailModel) View(width, height int) string {
	if m.err != nil {
		return mutedStyle.Render(fmt.Sprintf("Error: %v", m.err))
	}
	if m.issue == nil {
		return mutedStyle.Render("Loading...")
	}

	i := m.issue

	// 标题区
	statusColor := StatusColors[string(i.Status)]
	statusBadge := lipgloss.NewStyle().Bold(true).Foreground(statusColor).Render(string(i.Status))
	priColor := PriorityColors[int(i.Priority)]
	priBadge := lipgloss.NewStyle().Foreground(priColor).Render(i.Priority.String())

	title := titleStyle.Render(fmt.Sprintf("%s  %s", i.ShortID(), i.Title))
	meta := fmt.Sprintf("Status: %s  Priority: %s  Assignee: %s", statusBadge, priBadge, i.Assignee)

	var sections []string
	sections = append(sections, title, meta, "")

	// 描述
	if i.Description != "" {
		sections = append(sections, normalStyle.Render("Description:"))
		sections = append(sections, normalStyle.Render(i.Description), "")
	}

	// 标签
	if len(m.labels) > 0 {
		var labelParts []string
		for _, l := range m.labels {
			labelParts = append(labelParts, lipgloss.NewStyle().
				Foreground(lipgloss.Color(l.Color)).
				Render("["+l.Name+"]"))
		}
		sections = append(sections, "Labels: "+lipgloss.JoinHorizontal(lipgloss.Top, labelParts...), "")
	}

	// 日期和预估
	if i.DueDate != nil {
		sections = append(sections, fmt.Sprintf("Due: %s", i.DueDate.Format("2006-01-02")))
	}
	if i.Estimate != nil {
		sections = append(sections, fmt.Sprintf("Estimate: %dh", *i.Estimate))
	}

	// 子 Issue
	if len(m.children) > 0 {
		sections = append(sections, "", titleStyle.Render("Sub-issues:"))
		for _, child := range m.children {
			sc := StatusColors[string(child.Status)]
			badge := lipgloss.NewStyle().Foreground(sc).Render("●")
			sections = append(sections, fmt.Sprintf("  %s %s %s", badge, mutedStyle.Render(child.ShortID()), child.Title))
		}
	}

	// 评论
	if len(m.comments) > 0 {
		sections = append(sections, "", titleStyle.Render("Comments:"))
		for _, c := range m.comments {
			header := mutedStyle.Render(fmt.Sprintf("  %s @ %s", c.Author, c.CreatedAt.Format("01-02 15:04")))
			sections = append(sections, header, "  "+c.Body, "")
		}
	}

	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}
