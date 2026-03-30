// [Input] Store（提供 *sql.DB）
// [Output] RelationStore，提供 IssueRelation 增删查
// [Pos] 存储层，issue_relation 表的数据访问实现
package store

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/infinityflow/taskflow/internal/model"
)

// RelationStore IssueRelation 数据访问
type RelationStore struct {
	store *Store
}

// NewRelationStore 创建 RelationStore
func NewRelationStore(s *Store) *RelationStore {
	return &RelationStore{store: s}
}

// Add 创建关联关系
func (rs *RelationStore) Add(sourceID, targetID string, relType model.RelationType) (*model.IssueRelation, error) {
	r := &model.IssueRelation{
		ID:       uuid.New().String(),
		SourceID: sourceID,
		TargetID: targetID,
		Type:     relType,
	}

	_, err := rs.store.db.Exec(
		"INSERT INTO issue_relation (id, source_id, target_id, type) VALUES (?, ?, ?, ?)",
		r.ID, r.SourceID, r.TargetID, r.Type,
	)
	if err != nil {
		return nil, fmt.Errorf("add relation: %w", err)
	}
	return r, nil
}

// List 获取 Issue 相关的所有关联（作为 source 或 target）
func (rs *RelationStore) List(issueID string) ([]*model.IssueRelation, error) {
	rows, err := rs.store.db.Query(
		`SELECT id, source_id, target_id, type FROM issue_relation
		 WHERE source_id = ? OR target_id = ?
		 ORDER BY type`,
		issueID, issueID,
	)
	if err != nil {
		return nil, fmt.Errorf("list relations: %w", err)
	}
	defer rows.Close()

	var relations []*model.IssueRelation
	for rows.Next() {
		r := &model.IssueRelation{}
		if err := rows.Scan(&r.ID, &r.SourceID, &r.TargetID, &r.Type); err != nil {
			return nil, fmt.Errorf("scan relation: %w", err)
		}
		relations = append(relations, r)
	}
	return relations, rows.Err()
}

// Remove 删除关联关系
func (rs *RelationStore) Remove(id string) error {
	result, err := rs.store.db.Exec("DELETE FROM issue_relation WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("remove relation: %w", err)
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return fmt.Errorf("relation not found: %s", id)
	}
	return nil
}
