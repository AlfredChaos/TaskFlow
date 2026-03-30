// [Input] 无外部依赖
// [Output] Comment 结构体
// [Pos] 数据模型层，定义 Comment 实体
package model

import "time"

// Comment 评论实体
type Comment struct {
	ID        string    `json:"id"`
	IssueID   string    `json:"issue_id"`
	Body      string    `json:"body"`
	Author    string    `json:"author"`
	CreatedAt time.Time `json:"created_at"`
}
