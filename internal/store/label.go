// [Input] Store（提供 *sql.DB）
// [Output] LabelStore，提供 Label CRUD + Issue 关联
// [Pos] 存储层，Label 表和 issue_label 表的数据访问实现
package store

import (
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/infinityflow/taskflow/internal/model"
)

// LabelStore Label 数据访问
type LabelStore struct {
	store *Store
}

// NewLabelStore 创建 LabelStore
func NewLabelStore(s *Store) *LabelStore {
	return &LabelStore{store: s}
}

// Create 创建标签
func (ls *LabelStore) Create(name, color string) (*model.Label, error) {
	l := &model.Label{
		ID:    uuid.New().String(),
		Name:  name,
		Color: color,
	}

	_, err := ls.store.db.Exec(
		"INSERT INTO label (id, name, color) VALUES (?, ?, ?)",
		l.ID, l.Name, l.Color,
	)
	if err != nil {
		return nil, fmt.Errorf("create label: %w", err)
	}
	return l, nil
}

// List 获取所有标签
func (ls *LabelStore) List() ([]*model.Label, error) {
	rows, err := ls.store.db.Query("SELECT id, name, color FROM label ORDER BY name")
	if err != nil {
		return nil, fmt.Errorf("list labels: %w", err)
	}
	defer rows.Close()

	var labels []*model.Label
	for rows.Next() {
		l := &model.Label{}
		if err := rows.Scan(&l.ID, &l.Name, &l.Color); err != nil {
			return nil, fmt.Errorf("scan label: %w", err)
		}
		labels = append(labels, l)
	}
	return labels, rows.Err()
}

// GetByName 根据名称获取标签
func (ls *LabelStore) GetByName(name string) (*model.Label, error) {
	l := &model.Label{}
	err := ls.store.db.QueryRow(
		"SELECT id, name, color FROM label WHERE name = ?", name,
	).Scan(&l.ID, &l.Name, &l.Color)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("label not found: %s", name)
	}
	if err != nil {
		return nil, fmt.Errorf("get label: %w", err)
	}
	return l, nil
}

// AddToIssue 为 Issue 添加标签
func (ls *LabelStore) AddToIssue(issueID, labelName string) error {
	label, err := ls.GetByName(labelName)
	if err != nil {
		return err
	}

	_, err = ls.store.db.Exec(
		"INSERT OR IGNORE INTO issue_label (issue_id, label_id) VALUES (?, ?)",
		issueID, label.ID,
	)
	if err != nil {
		return fmt.Errorf("add label to issue: %w", err)
	}
	return nil
}

// RemoveFromIssue 移除 Issue 的标签
func (ls *LabelStore) RemoveFromIssue(issueID, labelName string) error {
	label, err := ls.GetByName(labelName)
	if err != nil {
		return err
	}

	_, err = ls.store.db.Exec(
		"DELETE FROM issue_label WHERE issue_id = ? AND label_id = ?",
		issueID, label.ID,
	)
	if err != nil {
		return fmt.Errorf("remove label from issue: %w", err)
	}
	return nil
}

// ListForIssue 获取 Issue 的所有标签
func (ls *LabelStore) ListForIssue(issueID string) ([]*model.Label, error) {
	rows, err := ls.store.db.Query(
		`SELECT l.id, l.name, l.color FROM label l
		 JOIN issue_label il ON l.id = il.label_id
		 WHERE il.issue_id = ? ORDER BY l.name`,
		issueID,
	)
	if err != nil {
		return nil, fmt.Errorf("list labels for issue: %w", err)
	}
	defer rows.Close()

	var labels []*model.Label
	for rows.Next() {
		l := &model.Label{}
		if err := rows.Scan(&l.ID, &l.Name, &l.Color); err != nil {
			return nil, fmt.Errorf("scan label: %w", err)
		}
		labels = append(labels, l)
	}
	return labels, rows.Err()
}
