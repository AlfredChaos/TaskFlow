// [Input] Store（提供 *sql.DB）
// [Output] ProjectStore，提供 Project CRUD 操作
// [Pos] 存储层，Project 表的数据访问实现
package store

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/infinityflow/taskflow/internal/model"
)

// ProjectStore Project 数据访问
type ProjectStore struct {
	store *Store
}

// NewProjectStore 创建 ProjectStore
func NewProjectStore(s *Store) *ProjectStore {
	return &ProjectStore{store: s}
}

// Create 创建项目
func (ps *ProjectStore) Create(name, description string) (*model.Project, error) {
	now := time.Now()
	p := &model.Project{
		ID:          uuid.New().String(),
		Name:        name,
		Description: description,
		Status:      model.ProjectStatusActive,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	_, err := ps.store.db.Exec(
		`INSERT INTO project (id, name, description, status, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		p.ID, p.Name, p.Description, p.Status, p.CreatedAt, p.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create project: %w", err)
	}
	return p, nil
}

// GetByID 根据 ID 获取项目
func (ps *ProjectStore) GetByID(id string) (*model.Project, error) {
	return ps.scanOne(
		"SELECT id, name, description, status, created_at, updated_at FROM project WHERE id = ?", id,
	)
}

// GetByName 根据名称获取项目
func (ps *ProjectStore) GetByName(name string) (*model.Project, error) {
	return ps.scanOne(
		"SELECT id, name, description, status, created_at, updated_at FROM project WHERE name = ?", name,
	)
}

// List 获取项目列表，可选状态过滤
func (ps *ProjectStore) List(status string) ([]*model.Project, error) {
	query := "SELECT id, name, description, status, created_at, updated_at FROM project"
	var args []any
	if status != "" {
		query += " WHERE status = ?"
		args = append(args, status)
	}
	query += " ORDER BY created_at DESC"

	rows, err := ps.store.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("list projects: %w", err)
	}
	defer rows.Close()

	var projects []*model.Project
	for rows.Next() {
		p := &model.Project{}
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Status, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan project: %w", err)
		}
		projects = append(projects, p)
	}
	return projects, rows.Err()
}

// ProjectUpdateParams 项目更新参数（nil 字段不更新）
type ProjectUpdateParams struct {
	Name        *string
	Description *string
	Status      *string
}

// Update 更新项目
func (ps *ProjectStore) Update(id string, params *ProjectUpdateParams) (*model.Project, error) {
	p, err := ps.GetByID(id)
	if err != nil {
		return nil, err
	}

	if params.Name != nil {
		p.Name = *params.Name
	}
	if params.Description != nil {
		p.Description = *params.Description
	}
	if params.Status != nil {
		p.Status = model.ProjectStatus(*params.Status)
	}
	p.UpdatedAt = time.Now()

	_, err = ps.store.db.Exec(
		`UPDATE project SET name=?, description=?, status=?, updated_at=? WHERE id=?`,
		p.Name, p.Description, p.Status, p.UpdatedAt, p.ID,
	)
	if err != nil {
		return nil, fmt.Errorf("update project: %w", err)
	}
	return p, nil
}

// Delete 删除项目
func (ps *ProjectStore) Delete(id string) error {
	result, err := ps.store.db.Exec("DELETE FROM project WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete project: %w", err)
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return fmt.Errorf("project not found: %s", id)
	}
	return nil
}

func (ps *ProjectStore) scanOne(query string, args ...any) (*model.Project, error) {
	p := &model.Project{}
	err := ps.store.db.QueryRow(query, args...).Scan(
		&p.ID, &p.Name, &p.Description, &p.Status, &p.CreatedAt, &p.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("project not found")
	}
	if err != nil {
		return nil, fmt.Errorf("query project: %w", err)
	}
	return p, nil
}
