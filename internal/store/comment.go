// [Input] Store（提供 *sql.DB）
// [Output] CommentStore，提供 Comment 增查
// [Pos] 存储层，Comment 表的数据访问实现
package store

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/infinityflow/taskflow/internal/model"
)

// CommentStore Comment 数据访问
type CommentStore struct {
	store *Store
}

// NewCommentStore 创建 CommentStore
func NewCommentStore(s *Store) *CommentStore {
	return &CommentStore{store: s}
}

// Add 添加评论
func (cs *CommentStore) Add(issueID, body, author string) (*model.Comment, error) {
	c := &model.Comment{
		ID:        uuid.New().String(),
		IssueID:   issueID,
		Body:      body,
		Author:    author,
		CreatedAt: time.Now(),
	}

	_, err := cs.store.db.Exec(
		"INSERT INTO comment (id, issue_id, body, author, created_at) VALUES (?, ?, ?, ?, ?)",
		c.ID, c.IssueID, c.Body, c.Author, c.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("add comment: %w", err)
	}
	return c, nil
}

// List 获取 Issue 的所有评论
func (cs *CommentStore) List(issueID string) ([]*model.Comment, error) {
	rows, err := cs.store.db.Query(
		"SELECT id, issue_id, body, author, created_at FROM comment WHERE issue_id = ? ORDER BY created_at ASC",
		issueID,
	)
	if err != nil {
		return nil, fmt.Errorf("list comments: %w", err)
	}
	defer rows.Close()

	var comments []*model.Comment
	for rows.Next() {
		c := &model.Comment{}
		if err := rows.Scan(&c.ID, &c.IssueID, &c.Body, &c.Author, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan comment: %w", err)
		}
		comments = append(comments, c)
	}
	return comments, rows.Err()
}
