// [Input] 无外部依赖
// [Output] Issue 结构体 + IssueStatus 状态机 + Priority 枚举
// [Pos] 数据模型层，定义 Issue 实体和状态流转规则
package model

import (
	"fmt"
	"time"
)

// IssueStatus Issue 状态
type IssueStatus string

const (
	IssueStatusBacklog    IssueStatus = "backlog"
	IssueStatusTodo       IssueStatus = "todo"
	IssueStatusInProgress IssueStatus = "in_progress"
	IssueStatusDone       IssueStatus = "done"
	IssueStatusCanceled   IssueStatus = "canceled"
)

// AllIssueStatuses 所有合法状态值
var AllIssueStatuses = []IssueStatus{
	IssueStatusBacklog,
	IssueStatusTodo,
	IssueStatusInProgress,
	IssueStatusDone,
	IssueStatusCanceled,
}

// validTransitions 状态机合法流转表
var validTransitions = map[IssueStatus][]IssueStatus{
	IssueStatusBacklog:    {IssueStatusTodo, IssueStatusCanceled},
	IssueStatusTodo:       {IssueStatusInProgress, IssueStatusCanceled},
	IssueStatusInProgress: {IssueStatusDone, IssueStatusTodo, IssueStatusCanceled},
	IssueStatusDone:       {IssueStatusTodo},
	IssueStatusCanceled:   {IssueStatusBacklog},
}

// CanTransitionTo 检查状态流转是否合法
func (s IssueStatus) CanTransitionTo(target IssueStatus) bool {
	targets, ok := validTransitions[s]
	if !ok {
		return false
	}
	for _, t := range targets {
		if t == target {
			return true
		}
	}
	return false
}

// ValidTargets 返回当前状态可流转的目标状态列表
func (s IssueStatus) ValidTargets() []IssueStatus {
	return validTransitions[s]
}

// ParseIssueStatus 将字符串解析为 IssueStatus，无效则报错
func ParseIssueStatus(s string) (IssueStatus, error) {
	status := IssueStatus(s)
	for _, valid := range AllIssueStatuses {
		if status == valid {
			return status, nil
		}
	}
	return "", fmt.Errorf("invalid status: %q, valid values: backlog, todo, in_progress, done, canceled", s)
}

// Priority 优先级
type Priority int

const (
	PriorityNone   Priority = 0
	PriorityUrgent Priority = 1
	PriorityHigh   Priority = 2
	PriorityNormal Priority = 3
	PriorityLow    Priority = 4
)

// PriorityLabel 优先级的可读标签
func (p Priority) String() string {
	switch p {
	case PriorityUrgent:
		return "Urgent"
	case PriorityHigh:
		return "High"
	case PriorityNormal:
		return "Normal"
	case PriorityLow:
		return "Low"
	default:
		return "None"
	}
}

// ParsePriority 将字符串解析为 Priority
func ParsePriority(s string) (Priority, error) {
	switch s {
	case "none", "0":
		return PriorityNone, nil
	case "urgent", "1":
		return PriorityUrgent, nil
	case "high", "2":
		return PriorityHigh, nil
	case "normal", "3":
		return PriorityNormal, nil
	case "low", "4":
		return PriorityLow, nil
	default:
		return 0, fmt.Errorf("invalid priority: %q, valid values: none, urgent, high, normal, low", s)
	}
}

// Issue 任务实体
type Issue struct {
	ID          string      `json:"id"`
	SeqNum      int         `json:"seq_num"`
	ProjectID   string      `json:"project_id"`
	ParentID    *string     `json:"parent_id,omitempty"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Status      IssueStatus `json:"status"`
	Priority    Priority    `json:"priority"`
	Assignee    string      `json:"assignee,omitempty"`
	DueDate     *time.Time  `json:"due_date,omitempty"`
	Estimate    *int        `json:"estimate,omitempty"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

// ShortID 返回 TF-{seq_num} 格式的短 ID
func (i *Issue) ShortID() string {
	return fmt.Sprintf("TF-%d", i.SeqNum)
}
