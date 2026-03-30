// [Input] 无外部依赖
// [Output] IssueRelation 结构体 + RelationType 枚举
// [Pos] 数据模型层，定义 Issue 关联关系实体
package model

import "fmt"

// RelationType 关联类型
type RelationType string

const (
	RelationBlocks    RelationType = "blocks"
	RelationRelated   RelationType = "related"
	RelationDuplicate RelationType = "duplicate"
)

// ParseRelationType 将字符串解析为 RelationType
func ParseRelationType(s string) (RelationType, error) {
	switch s {
	case "blocks":
		return RelationBlocks, nil
	case "related":
		return RelationRelated, nil
	case "duplicate":
		return RelationDuplicate, nil
	default:
		return "", fmt.Errorf("invalid relation type: %q, valid values: blocks, related, duplicate", s)
	}
}

// IssueRelation Issue 关联关系
type IssueRelation struct {
	ID       string       `json:"id"`
	SourceID string       `json:"source_id"`
	TargetID string       `json:"target_id"`
	Type     RelationType `json:"type"`
}
