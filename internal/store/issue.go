// [Input] Store（提供 *sql.DB + NextSeqNum）
// [Output] IssueStore，提供 Issue CRUD + 状态流转 + 短ID查询
// [Pos] 存储层，Issue 表的数据访问实现
package store

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infinityflow/taskflow/internal/model"
)

// IssueStore Issue 数据访问
type IssueStore struct {
	store *Store
}

// NewIssueStore 创建 IssueStore
func NewIssueStore(s *Store) *IssueStore {
	return &IssueStore{store: s}
}

// IssueCreateParams 创建 Issue 的参数
type IssueCreateParams struct {
	ProjectID   string
	ParentID    *string
	Title       string
	Description string
	Priority    model.Priority
	Assignee    string
	DueDate     *time.Time
	Estimate    *int
}

// Create 创建 Issue，自动分配序号和默认状态
func (is *IssueStore) Create(params *IssueCreateParams) (*model.Issue, error) {
	seq, err := is.store.NextSeqNum()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	issue := &model.Issue{
		ID:          uuid.New().String(),
		SeqNum:      seq,
		ProjectID:   params.ProjectID,
		ParentID:    params.ParentID,
		Title:       params.Title,
		Description: params.Description,
		Status:      model.IssueStatusBacklog,
		Priority:    params.Priority,
		Assignee:    params.Assignee,
		DueDate:     params.DueDate,
		Estimate:    params.Estimate,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	_, err = is.store.db.Exec(
		`INSERT INTO issue (id, seq_num, project_id, parent_id, title, description,
			status, priority, assignee, due_date, estimate, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		issue.ID, issue.SeqNum, issue.ProjectID, issue.ParentID,
		issue.Title, issue.Description, issue.Status, issue.Priority,
		issue.Assignee, issue.DueDate, issue.Estimate,
		issue.CreatedAt, issue.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create issue: %w", err)
	}
	return issue, nil
}

// GetByID 根据 UUID 获取 Issue
func (is *IssueStore) GetByID(id string) (*model.Issue, error) {
	return is.scanOne(
		`SELECT id, seq_num, project_id, parent_id, title, description,
			status, priority, assignee, due_date, estimate, created_at, updated_at
		 FROM issue WHERE id = ?`, id,
	)
}

// GetByShortID 根据短 ID（TF-42）获取 Issue
func (is *IssueStore) GetByShortID(shortID string) (*model.Issue, error) {
	seq, err := parseShortID(shortID)
	if err != nil {
		return nil, err
	}
	return is.scanOne(
		`SELECT id, seq_num, project_id, parent_id, title, description,
			status, priority, assignee, due_date, estimate, created_at, updated_at
		 FROM issue WHERE seq_num = ?`, seq,
	)
}

// Resolve 解析 ID：支持短 ID（TF-42）和 UUID
func (is *IssueStore) Resolve(idOrShort string) (*model.Issue, error) {
	if strings.HasPrefix(strings.ToUpper(idOrShort), "TF-") {
		return is.GetByShortID(idOrShort)
	}
	return is.GetByID(idOrShort)
}

// IssueListParams 列表查询参数
type IssueListParams struct {
	ProjectID string
	ParentID  *string
	Status    string
	Assignee  string
	Priority  string
	Label     string
}

// List 查询 Issue 列表
func (is *IssueStore) List(params *IssueListParams) ([]*model.Issue, error) {
	query := `SELECT i.id, i.seq_num, i.project_id, i.parent_id, i.title, i.description,
		i.status, i.priority, i.assignee, i.due_date, i.estimate, i.created_at, i.updated_at
		FROM issue i`
	var conditions []string
	var args []any

	if params.Label != "" {
		query += ` JOIN issue_label il ON i.id = il.issue_id JOIN label l ON il.label_id = l.id`
		conditions = append(conditions, "l.name = ?")
		args = append(args, params.Label)
	}

	if params.ProjectID != "" {
		conditions = append(conditions, "i.project_id = ?")
		args = append(args, params.ProjectID)
	}
	if params.Status != "" {
		conditions = append(conditions, "i.status = ?")
		args = append(args, params.Status)
	}
	if params.Assignee != "" {
		conditions = append(conditions, "i.assignee = ?")
		args = append(args, params.Assignee)
	}
	if params.Priority != "" {
		p, err := model.ParsePriority(params.Priority)
		if err != nil {
			return nil, err
		}
		conditions = append(conditions, "i.priority = ?")
		args = append(args, int(p))
	}
	if params.ParentID != nil {
		if *params.ParentID == "" {
			// 仅顶级 Issue
			conditions = append(conditions, "i.parent_id IS NULL")
		} else {
			conditions = append(conditions, "i.parent_id = ?")
			args = append(args, *params.ParentID)
		}
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY i.created_at DESC"

	rows, err := is.store.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("list issues: %w", err)
	}
	defer rows.Close()

	var issues []*model.Issue
	for rows.Next() {
		issue, err := scanIssueRow(rows)
		if err != nil {
			return nil, err
		}
		issues = append(issues, issue)
	}
	return issues, rows.Err()
}

// IssueUpdateParams Issue 更新参数
type IssueUpdateParams struct {
	Title       *string
	Description *string
	Priority    *model.Priority
	Assignee    *string
	DueDate     *time.Time
	Estimate    *int
}

// Update 更新 Issue 字段（不含状态流转）
func (is *IssueStore) Update(id string, params *IssueUpdateParams) (*model.Issue, error) {
	issue, err := is.GetByID(id)
	if err != nil {
		return nil, err
	}

	if params.Title != nil {
		issue.Title = *params.Title
	}
	if params.Description != nil {
		issue.Description = *params.Description
	}
	if params.Priority != nil {
		issue.Priority = *params.Priority
	}
	if params.Assignee != nil {
		issue.Assignee = *params.Assignee
	}
	if params.DueDate != nil {
		issue.DueDate = params.DueDate
	}
	if params.Estimate != nil {
		issue.Estimate = params.Estimate
	}
	issue.UpdatedAt = time.Now()

	_, err = is.store.db.Exec(
		`UPDATE issue SET title=?, description=?, priority=?, assignee=?,
			due_date=?, estimate=?, updated_at=? WHERE id=?`,
		issue.Title, issue.Description, issue.Priority, issue.Assignee,
		issue.DueDate, issue.Estimate, issue.UpdatedAt, issue.ID,
	)
	if err != nil {
		return nil, fmt.Errorf("update issue: %w", err)
	}
	return issue, nil
}

// Move 状态流转（带合法性校验）
func (is *IssueStore) Move(id string, target model.IssueStatus) (*model.Issue, error) {
	issue, err := is.GetByID(id)
	if err != nil {
		return nil, err
	}

	if !issue.Status.CanTransitionTo(target) {
		return nil, fmt.Errorf(
			"invalid transition: %s -> %s (valid targets: %v)",
			issue.Status, target, issue.Status.ValidTargets(),
		)
	}

	issue.Status = target
	issue.UpdatedAt = time.Now()

	_, err = is.store.db.Exec(
		"UPDATE issue SET status=?, updated_at=? WHERE id=?",
		issue.Status, issue.UpdatedAt, issue.ID,
	)
	if err != nil {
		return nil, fmt.Errorf("move issue: %w", err)
	}
	return issue, nil
}

// Delete 删除 Issue
func (is *IssueStore) Delete(id string) error {
	result, err := is.store.db.Exec("DELETE FROM issue WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete issue: %w", err)
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return fmt.Errorf("issue not found: %s", id)
	}
	return nil
}

// parseShortID 解析 TF-42 格式为 seq_num
func parseShortID(shortID string) (int, error) {
	upper := strings.ToUpper(shortID)
	if !strings.HasPrefix(upper, "TF-") {
		return 0, fmt.Errorf("invalid short ID format: %q (expected TF-N)", shortID)
	}
	num, err := strconv.Atoi(upper[3:])
	if err != nil {
		return 0, fmt.Errorf("invalid short ID number: %q", shortID)
	}
	return num, nil
}

type scannable interface {
	Scan(dest ...any) error
}

func scanIssueRow(row scannable) (*model.Issue, error) {
	i := &model.Issue{}
	err := row.Scan(
		&i.ID, &i.SeqNum, &i.ProjectID, &i.ParentID, &i.Title, &i.Description,
		&i.Status, &i.Priority, &i.Assignee, &i.DueDate, &i.Estimate,
		&i.CreatedAt, &i.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("issue not found")
	}
	if err != nil {
		return nil, fmt.Errorf("scan issue: %w", err)
	}
	return i, nil
}

func (is *IssueStore) scanOne(query string, args ...any) (*model.Issue, error) {
	return scanIssueRow(is.store.db.QueryRow(query, args...))
}
