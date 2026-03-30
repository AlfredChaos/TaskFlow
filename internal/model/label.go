// [Input] 无外部依赖
// [Output] Label 结构体
// [Pos] 数据模型层，定义 Label 实体
package model

// Label 标签实体
type Label struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color,omitempty"`
}
