# TaskFlow Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a terminal-native project management tool (CLI Linear clone) with Golang + Bubble Tea TUI + SQLite storage.

**Architecture:** Three-layer task structure (Project → Issue → SubIssue) with state machine enforcement. Dual-mode operation: interactive TUI for humans, CLI subcommands with JSON output for Agent integration. Local SQLite single-file database, zero external dependencies.

**Tech Stack:** Go 1.22+, Bubble Tea/Lip Gloss/Bubbles, Cobra, modernc.org/sqlite, tablewriter, google/uuid

---

## File Structure

```
taskflow/
├── cmd/taskflow/main.go                 # 入口：解析 CLI 或启动 TUI
├── internal/
│   ├── model/
│   │   ├── project.go                   # Project 结构体
│   │   ├── issue.go                     # Issue 结构体 + 状态机
│   │   ├── comment.go                   # Comment 结构体
│   │   ├── label.go                     # Label 结构体
│   │   └── relation.go                  # IssueRelation 结构体
│   ├── store/
│   │   ├── store.go                     # Store 接口 + SQLite 初始化 + migration
│   │   ├── project.go                   # ProjectStore 实现
│   │   ├── issue.go                     # IssueStore 实现
│   │   ├── comment.go                   # CommentStore 实现
│   │   ├── label.go                     # LabelStore 实现
│   │   └── relation.go                  # RelationStore 实现
│   ├── cli/
│   │   ├── root.go                      # Cobra 根命令 + 全局 flags
│   │   ├── project.go                   # project 子命令组
│   │   ├── issue.go                     # issue 子命令组
│   │   ├── comment.go                   # comment 子命令组
│   │   ├── label.go                     # label 子命令组
│   │   ├── relation.go                  # relation 子命令组
│   │   └── output.go                    # JSON/Table/Quiet 输出格式化
│   └── tui/
│       ├── app.go                       # Bubble Tea 主 Model（路由/视图切换）
│       ├── projects.go                  # Projects 列表视图
│       ├── board.go                     # Board 看板视图
│       ├── list.go                      # List 列表视图
│       ├── detail.go                    # Issue 详情视图
│       ├── editor.go                    # 创建/编辑表单
│       └── styles.go                    # Lip Gloss 样式常量
├── go.mod
├── go.sum
├── Makefile
└── .claude/skills/taskflow/
    ├── skill.md                         # Agent 操作指南入口
    ├── commands.md                      # 完整命令参考
    └── workflows.md                     # 常见工作流
```

---

### Task 1: Project Scaffold + Go Module

**Files:**
- Create: `go.mod`
- Create: `cmd/taskflow/main.go`
- Create: `Makefile`

- [ ] **Step 1: Initialize Go module**

```bash
cd /Users/alfredchaos/home/infinityflow/TaskFlow
go mod init github.com/infinityflow/taskflow
```

- [ ] **Step 2: Create main.go entry point**

Create `cmd/taskflow/main.go`:

```go
// [Input] CLI 参数、环境变量
// [Output] 启动 TUI 或执行 CLI 子命令
// [Pos] 程序入口，分发到 cli 或 tui 包
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("taskflow v0.1.0")
	os.Exit(0)
}
```

- [ ] **Step 3: Create Makefile**

Create `Makefile`:

```makefile
.PHONY: build run test clean

BINARY=taskflow
BUILD_DIR=bin

build:
	go build -o $(BUILD_DIR)/$(BINARY) ./cmd/taskflow/

run:
	go run ./cmd/taskflow/

test:
	go test -v -race ./...

clean:
	rm -rf $(BUILD_DIR)
```

- [ ] **Step 4: Build and verify**

```bash
make build
./bin/taskflow
```

Expected: `taskflow v0.1.0`

- [ ] **Step 5: Commit**

```bash
git init
git add go.mod cmd/ Makefile docs/
git commit -m "chore: scaffold project with Go module and entry point"
```

---

### Task 2: Data Models

**Files:**
- Create: `internal/model/project.go`
- Create: `internal/model/issue.go`
- Create: `internal/model/comment.go`
- Create: `internal/model/label.go`
- Create: `internal/model/relation.go`

- [ ] **Step 1: Install uuid dependency**

```bash
go get github.com/google/uuid
```

- [ ] **Step 2: Create Project model**

Create `internal/model/project.go`:

```go
// [Input] 无外部依赖
// [Output] Project 结构体，供 store 和 cli/tui 使用
// [Pos] 数据模型层，定义 Project 实体
package model

import "time"

// ProjectStatus 项目状态
type ProjectStatus string

const (
	ProjectStatusActive   ProjectStatus = "active"
	ProjectStatusArchived ProjectStatus = "archived"
)

// Project 项目实体
type Project struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Status      ProjectStatus `json:"status"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}
```

- [ ] **Step 3: Create Issue model with state machine**

Create `internal/model/issue.go`:

```go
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
```

- [ ] **Step 4: Create Comment model**

Create `internal/model/comment.go`:

```go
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
```

- [ ] **Step 5: Create Label model**

Create `internal/model/label.go`:

```go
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
```

- [ ] **Step 6: Create Relation model**

Create `internal/model/relation.go`:

```go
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
```

- [ ] **Step 7: Write model tests**

Create `internal/model/issue_test.go`:

```go
package model

import "testing"

func TestIssueStatus_CanTransitionTo(t *testing.T) {
	tests := []struct {
		from   IssueStatus
		to     IssueStatus
		expect bool
	}{
		{IssueStatusBacklog, IssueStatusTodo, true},
		{IssueStatusTodo, IssueStatusInProgress, true},
		{IssueStatusInProgress, IssueStatusDone, true},
		{IssueStatusInProgress, IssueStatusTodo, true},
		{IssueStatusDone, IssueStatusTodo, true},
		{IssueStatusCanceled, IssueStatusBacklog, true},
		{IssueStatusBacklog, IssueStatusCanceled, true},
		{IssueStatusTodo, IssueStatusCanceled, true},
		{IssueStatusInProgress, IssueStatusCanceled, true},
		// 非法流转
		{IssueStatusBacklog, IssueStatusDone, false},
		{IssueStatusBacklog, IssueStatusInProgress, false},
		{IssueStatusTodo, IssueStatusDone, false},
		{IssueStatusDone, IssueStatusInProgress, false},
		{IssueStatusCanceled, IssueStatusTodo, false},
		{IssueStatusCanceled, IssueStatusDone, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.from)+"->"+string(tt.to), func(t *testing.T) {
			got := tt.from.CanTransitionTo(tt.to)
			if got != tt.expect {
				t.Errorf("CanTransitionTo(%s, %s) = %v, want %v", tt.from, tt.to, got, tt.expect)
			}
		})
	}
}

func TestParseIssueStatus(t *testing.T) {
	tests := []struct {
		input   string
		want    IssueStatus
		wantErr bool
	}{
		{"backlog", IssueStatusBacklog, false},
		{"todo", IssueStatusTodo, false},
		{"in_progress", IssueStatusInProgress, false},
		{"done", IssueStatusDone, false},
		{"canceled", IssueStatusCanceled, false},
		{"invalid", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseIssueStatus(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseIssueStatus(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("ParseIssueStatus(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestParsePriority(t *testing.T) {
	tests := []struct {
		input   string
		want    Priority
		wantErr bool
	}{
		{"none", PriorityNone, false},
		{"urgent", PriorityUrgent, false},
		{"high", PriorityHigh, false},
		{"normal", PriorityNormal, false},
		{"low", PriorityLow, false},
		{"1", PriorityUrgent, false},
		{"xyz", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParsePriority(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParsePriority(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("ParsePriority(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestIssue_ShortID(t *testing.T) {
	issue := &Issue{SeqNum: 42}
	if got := issue.ShortID(); got != "TF-42" {
		t.Errorf("ShortID() = %q, want %q", got, "TF-42")
	}
}
```

- [ ] **Step 8: Run tests**

```bash
go test -v ./internal/model/...
```

Expected: All PASS

- [ ] **Step 9: Commit**

```bash
git add internal/model/
git commit -m "feat(model): add data models with state machine and priority"
```

---

### Task 3: SQLite Store — Init + Migration

**Files:**
- Create: `internal/store/store.go`

- [ ] **Step 1: Install SQLite dependency**

```bash
go get modernc.org/sqlite
```

- [ ] **Step 2: Create store.go with DB init and migration**

Create `internal/store/store.go`:

```go
// [Input] 数据库文件路径（默认 ~/.taskflow/taskflow.db）
// [Output] Store 结构体，持有 *sql.DB 连接，供各子 Store 使用
// [Pos] 存储层入口，负责 SQLite 初始化、建表迁移、连接管理
package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// Store 数据库存储层
type Store struct {
	db *sql.DB
}

// New 创建并初始化 Store，自动执行数据库迁移
func New(dbPath string) (*Store, error) {
	if dbPath == "" {
		dbPath = defaultDBPath()
	}

	// 确保目录存在
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create db directory: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	// 启用外键约束
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		db.Close()
		return nil, fmt.Errorf("enable foreign keys: %w", err)
	}

	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate database: %w", err)
	}

	return s, nil
}

// Close 关闭数据库连接
func (s *Store) Close() error {
	return s.db.Close()
}

// DB 返回底层 *sql.DB，供子 Store 使用
func (s *Store) DB() *sql.DB {
	return s.db
}

// defaultDBPath 返回默认数据库路径 ~/.taskflow/taskflow.db
func defaultDBPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".taskflow", "taskflow.db")
}

// GetDBPath 从环境变量或默认路径获取数据库路径
func GetDBPath() string {
	if p := os.Getenv("TASKFLOW_DB_PATH"); p != "" {
		return p
	}
	return defaultDBPath()
}

// migrate 执行数据库建表迁移
func (s *Store) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS project (
		id          TEXT PRIMARY KEY,
		name        TEXT NOT NULL UNIQUE,
		description TEXT DEFAULT '',
		status      TEXT NOT NULL DEFAULT 'active',
		created_at  DATETIME NOT NULL,
		updated_at  DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS issue (
		id          TEXT PRIMARY KEY,
		seq_num     INTEGER UNIQUE,
		project_id  TEXT NOT NULL REFERENCES project(id) ON DELETE CASCADE,
		parent_id   TEXT REFERENCES issue(id) ON DELETE SET NULL,
		title       TEXT NOT NULL,
		description TEXT DEFAULT '',
		status      TEXT NOT NULL DEFAULT 'backlog',
		priority    INTEGER NOT NULL DEFAULT 3,
		assignee    TEXT DEFAULT '',
		due_date    DATE,
		estimate    INTEGER,
		created_at  DATETIME NOT NULL,
		updated_at  DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS label (
		id    TEXT PRIMARY KEY,
		name  TEXT NOT NULL UNIQUE,
		color TEXT DEFAULT ''
	);

	CREATE TABLE IF NOT EXISTS issue_label (
		issue_id TEXT NOT NULL REFERENCES issue(id) ON DELETE CASCADE,
		label_id TEXT NOT NULL REFERENCES label(id) ON DELETE CASCADE,
		PRIMARY KEY (issue_id, label_id)
	);

	CREATE TABLE IF NOT EXISTS comment (
		id         TEXT PRIMARY KEY,
		issue_id   TEXT NOT NULL REFERENCES issue(id) ON DELETE CASCADE,
		body       TEXT NOT NULL,
		author     TEXT NOT NULL,
		created_at DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS issue_relation (
		id        TEXT PRIMARY KEY,
		source_id TEXT NOT NULL REFERENCES issue(id) ON DELETE CASCADE,
		target_id TEXT NOT NULL REFERENCES issue(id) ON DELETE CASCADE,
		type      TEXT NOT NULL,
		UNIQUE(source_id, target_id, type)
	);

	-- seq_num 自增序列表
	CREATE TABLE IF NOT EXISTS seq_counter (
		name  TEXT PRIMARY KEY,
		value INTEGER NOT NULL DEFAULT 0
	);

	INSERT OR IGNORE INTO seq_counter (name, value) VALUES ('issue_seq', 0);
	`

	_, err := s.db.Exec(schema)
	return err
}

// NextSeqNum 获取下一个 Issue 序号（原子自增）
func (s *Store) NextSeqNum() (int, error) {
	var seq int
	err := s.db.QueryRow(`
		UPDATE seq_counter SET value = value + 1 WHERE name = 'issue_seq'
		RETURNING value
	`).Scan(&seq)
	if err != nil {
		return 0, fmt.Errorf("next seq num: %w", err)
	}
	return seq, nil
}
```

- [ ] **Step 3: Write store init test**

Create `internal/store/store_test.go`:

```go
package store

import (
	"os"
	"path/filepath"
	"testing"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	s, err := New(dbPath)
	if err != nil {
		t.Fatalf("New(%q) failed: %v", dbPath, err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestNew_CreatesDatabase(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "sub", "test.db")
	s, err := New(dbPath)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	defer s.Close()

	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Error("database file not created")
	}
}

func TestNew_MigrationCreatesAllTables(t *testing.T) {
	s := newTestStore(t)

	tables := []string{"project", "issue", "label", "issue_label", "comment", "issue_relation", "seq_counter"}
	for _, table := range tables {
		var name string
		err := s.DB().QueryRow(
			"SELECT name FROM sqlite_master WHERE type='table' AND name=?", table,
		).Scan(&name)
		if err != nil {
			t.Errorf("table %q not found: %v", table, err)
		}
	}
}

func TestNextSeqNum(t *testing.T) {
	s := newTestStore(t)

	seq1, err := s.NextSeqNum()
	if err != nil {
		t.Fatalf("NextSeqNum() error: %v", err)
	}
	if seq1 != 1 {
		t.Errorf("first seq = %d, want 1", seq1)
	}

	seq2, err := s.NextSeqNum()
	if err != nil {
		t.Fatalf("NextSeqNum() error: %v", err)
	}
	if seq2 != 2 {
		t.Errorf("second seq = %d, want 2", seq2)
	}
}
```

- [ ] **Step 4: Run tests**

```bash
go test -v ./internal/store/...
```

Expected: All PASS

- [ ] **Step 5: Commit**

```bash
git add internal/store/store.go internal/store/store_test.go go.mod go.sum
git commit -m "feat(store): SQLite init with migration and seq counter"
```

---

### Task 4: Project Store CRUD

**Files:**
- Create: `internal/store/project.go`
- Test: `internal/store/project_test.go`

- [ ] **Step 1: Write project store tests**

Create `internal/store/project_test.go`:

```go
package store

import (
	"testing"

	"github.com/infinityflow/taskflow/internal/model"
)

func TestProjectStore_Create(t *testing.T) {
	s := newTestStore(t)
	ps := NewProjectStore(s)

	p, err := ps.Create("Sprint 1", "First sprint")
	if err != nil {
		t.Fatalf("Create() error: %v", err)
	}
	if p.Name != "Sprint 1" {
		t.Errorf("Name = %q, want %q", p.Name, "Sprint 1")
	}
	if p.Status != model.ProjectStatusActive {
		t.Errorf("Status = %q, want %q", p.Status, model.ProjectStatusActive)
	}
	if p.ID == "" {
		t.Error("ID should not be empty")
	}
}

func TestProjectStore_Create_DuplicateName(t *testing.T) {
	s := newTestStore(t)
	ps := NewProjectStore(s)

	_, err := ps.Create("Sprint 1", "")
	if err != nil {
		t.Fatalf("Create() error: %v", err)
	}

	_, err = ps.Create("Sprint 1", "")
	if err == nil {
		t.Error("expected error for duplicate name")
	}
}

func TestProjectStore_GetByID(t *testing.T) {
	s := newTestStore(t)
	ps := NewProjectStore(s)

	created, _ := ps.Create("Test", "")
	got, err := ps.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID() error: %v", err)
	}
	if got.Name != "Test" {
		t.Errorf("Name = %q, want %q", got.Name, "Test")
	}
}

func TestProjectStore_GetByName(t *testing.T) {
	s := newTestStore(t)
	ps := NewProjectStore(s)

	ps.Create("Alpha", "")
	got, err := ps.GetByName("Alpha")
	if err != nil {
		t.Fatalf("GetByName() error: %v", err)
	}
	if got.Name != "Alpha" {
		t.Errorf("Name = %q, want %q", got.Name, "Alpha")
	}
}

func TestProjectStore_List(t *testing.T) {
	s := newTestStore(t)
	ps := NewProjectStore(s)

	ps.Create("A", "")
	ps.Create("B", "")

	list, err := ps.List("")
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if len(list) != 2 {
		t.Errorf("len = %d, want 2", len(list))
	}
}

func TestProjectStore_List_FilterStatus(t *testing.T) {
	s := newTestStore(t)
	ps := NewProjectStore(s)

	p, _ := ps.Create("A", "")
	ps.Create("B", "")
	ps.Update(p.ID, &ProjectUpdateParams{Status: strPtr("archived")})

	list, err := ps.List("active")
	if err != nil {
		t.Fatalf("List(active) error: %v", err)
	}
	if len(list) != 1 {
		t.Errorf("len = %d, want 1", len(list))
	}
}

func TestProjectStore_Update(t *testing.T) {
	s := newTestStore(t)
	ps := NewProjectStore(s)

	p, _ := ps.Create("Old", "")
	updated, err := ps.Update(p.ID, &ProjectUpdateParams{Name: strPtr("New")})
	if err != nil {
		t.Fatalf("Update() error: %v", err)
	}
	if updated.Name != "New" {
		t.Errorf("Name = %q, want %q", updated.Name, "New")
	}
}

func TestProjectStore_Delete(t *testing.T) {
	s := newTestStore(t)
	ps := NewProjectStore(s)

	p, _ := ps.Create("ToDelete", "")
	err := ps.Delete(p.ID)
	if err != nil {
		t.Fatalf("Delete() error: %v", err)
	}

	_, err = ps.GetByID(p.ID)
	if err == nil {
		t.Error("expected error after delete")
	}
}

func strPtr(s string) *string { return &s }
```

- [ ] **Step 2: Run tests to verify they fail**

```bash
go test -v ./internal/store/...
```

Expected: compilation error — `NewProjectStore` not defined

- [ ] **Step 3: Implement project store**

Create `internal/store/project.go`:

```go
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
```

- [ ] **Step 4: Run tests**

```bash
go test -v ./internal/store/...
```

Expected: All PASS

- [ ] **Step 5: Commit**

```bash
git add internal/store/project.go internal/store/project_test.go
git commit -m "feat(store): add Project CRUD with tests"
```

---

### Task 5: Issue Store CRUD

**Files:**
- Create: `internal/store/issue.go`
- Test: `internal/store/issue_test.go`

- [ ] **Step 1: Write issue store tests**

Create `internal/store/issue_test.go`:

```go
package store

import (
	"testing"

	"github.com/infinityflow/taskflow/internal/model"
)

func createTestProject(t *testing.T, s *Store) *model.Project {
	t.Helper()
	ps := NewProjectStore(s)
	p, err := ps.Create("TestProject", "")
	if err != nil {
		t.Fatalf("create test project: %v", err)
	}
	return p
}

func TestIssueStore_Create(t *testing.T) {
	s := newTestStore(t)
	p := createTestProject(t, s)
	is := NewIssueStore(s)

	issue, err := is.Create(&IssueCreateParams{
		ProjectID: p.ID,
		Title:     "Fix login bug",
		Priority:  model.PriorityHigh,
	})
	if err != nil {
		t.Fatalf("Create() error: %v", err)
	}
	if issue.SeqNum != 1 {
		t.Errorf("SeqNum = %d, want 1", issue.SeqNum)
	}
	if issue.ShortID() != "TF-1" {
		t.Errorf("ShortID() = %q, want TF-1", issue.ShortID())
	}
	if issue.Status != model.IssueStatusBacklog {
		t.Errorf("Status = %q, want backlog", issue.Status)
	}
}

func TestIssueStore_Create_SubIssue(t *testing.T) {
	s := newTestStore(t)
	p := createTestProject(t, s)
	is := NewIssueStore(s)

	parent, _ := is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "Epic"})
	child, err := is.Create(&IssueCreateParams{
		ProjectID: p.ID,
		Title:     "Sub task",
		ParentID:  &parent.ID,
	})
	if err != nil {
		t.Fatalf("Create sub-issue error: %v", err)
	}
	if child.ParentID == nil || *child.ParentID != parent.ID {
		t.Error("ParentID not set correctly")
	}
}

func TestIssueStore_GetByShortID(t *testing.T) {
	s := newTestStore(t)
	p := createTestProject(t, s)
	is := NewIssueStore(s)

	is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "Test"})
	got, err := is.GetByShortID("TF-1")
	if err != nil {
		t.Fatalf("GetByShortID() error: %v", err)
	}
	if got.Title != "Test" {
		t.Errorf("Title = %q, want Test", got.Title)
	}
}

func TestIssueStore_List_FilterByStatus(t *testing.T) {
	s := newTestStore(t)
	p := createTestProject(t, s)
	is := NewIssueStore(s)

	is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "A"})
	issue2, _ := is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "B"})
	is.Move(issue2.ID, model.IssueStatusTodo)

	list, err := is.List(&IssueListParams{ProjectID: p.ID, Status: "todo"})
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if len(list) != 1 {
		t.Errorf("len = %d, want 1", len(list))
	}
}

func TestIssueStore_Move_ValidTransition(t *testing.T) {
	s := newTestStore(t)
	p := createTestProject(t, s)
	is := NewIssueStore(s)

	issue, _ := is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "Test"})
	updated, err := is.Move(issue.ID, model.IssueStatusTodo)
	if err != nil {
		t.Fatalf("Move() error: %v", err)
	}
	if updated.Status != model.IssueStatusTodo {
		t.Errorf("Status = %q, want todo", updated.Status)
	}
}

func TestIssueStore_Move_InvalidTransition(t *testing.T) {
	s := newTestStore(t)
	p := createTestProject(t, s)
	is := NewIssueStore(s)

	issue, _ := is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "Test"})
	_, err := is.Move(issue.ID, model.IssueStatusDone)
	if err == nil {
		t.Error("expected error for invalid transition backlog -> done")
	}
}

func TestIssueStore_Delete(t *testing.T) {
	s := newTestStore(t)
	p := createTestProject(t, s)
	is := NewIssueStore(s)

	issue, _ := is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "Test"})
	err := is.Delete(issue.ID)
	if err != nil {
		t.Fatalf("Delete() error: %v", err)
	}

	_, err = is.GetByID(issue.ID)
	if err == nil {
		t.Error("expected error after delete")
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

```bash
go test -v ./internal/store/...
```

Expected: compilation error — `NewIssueStore` not defined

- [ ] **Step 3: Implement issue store**

Create `internal/store/issue.go`:

```go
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
```

- [ ] **Step 4: Run tests**

```bash
go test -v ./internal/store/...
```

Expected: All PASS

- [ ] **Step 5: Commit**

```bash
git add internal/store/issue.go internal/store/issue_test.go
git commit -m "feat(store): add Issue CRUD with state machine enforcement"
```

---

### Task 6: Comment, Label, Relation Stores

**Files:**
- Create: `internal/store/comment.go`
- Create: `internal/store/label.go`
- Create: `internal/store/relation.go`
- Test: `internal/store/comment_test.go`
- Test: `internal/store/label_test.go`
- Test: `internal/store/relation_test.go`

- [ ] **Step 1: Write comment store tests**

Create `internal/store/comment_test.go`:

```go
package store

import "testing"

func TestCommentStore_AddAndList(t *testing.T) {
	s := newTestStore(t)
	p := createTestProject(t, s)
	is := NewIssueStore(s)
	cs := NewCommentStore(s)

	issue, _ := is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "Test"})

	c, err := cs.Add(issue.ID, "First comment", "alice")
	if err != nil {
		t.Fatalf("Add() error: %v", err)
	}
	if c.Body != "First comment" {
		t.Errorf("Body = %q, want %q", c.Body, "First comment")
	}

	cs.Add(issue.ID, "Second comment", "bob")

	list, err := cs.List(issue.ID)
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if len(list) != 2 {
		t.Errorf("len = %d, want 2", len(list))
	}
}
```

- [ ] **Step 2: Write label store tests**

Create `internal/store/label_test.go`:

```go
package store

import "testing"

func TestLabelStore_CreateAndList(t *testing.T) {
	s := newTestStore(t)
	ls := NewLabelStore(s)

	l, err := ls.Create("bug", "#ff0000")
	if err != nil {
		t.Fatalf("Create() error: %v", err)
	}
	if l.Name != "bug" {
		t.Errorf("Name = %q, want bug", l.Name)
	}

	list, err := ls.List()
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if len(list) != 1 {
		t.Errorf("len = %d, want 1", len(list))
	}
}

func TestLabelStore_AddToIssue(t *testing.T) {
	s := newTestStore(t)
	p := createTestProject(t, s)
	is := NewIssueStore(s)
	ls := NewLabelStore(s)

	issue, _ := is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "Test"})
	label, _ := ls.Create("bug", "#ff0000")

	err := ls.AddToIssue(issue.ID, label.Name)
	if err != nil {
		t.Fatalf("AddToIssue() error: %v", err)
	}

	labels, err := ls.ListForIssue(issue.ID)
	if err != nil {
		t.Fatalf("ListForIssue() error: %v", err)
	}
	if len(labels) != 1 {
		t.Errorf("len = %d, want 1", len(labels))
	}
}

func TestLabelStore_RemoveFromIssue(t *testing.T) {
	s := newTestStore(t)
	p := createTestProject(t, s)
	is := NewIssueStore(s)
	ls := NewLabelStore(s)

	issue, _ := is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "Test"})
	ls.Create("bug", "")
	ls.AddToIssue(issue.ID, "bug")

	err := ls.RemoveFromIssue(issue.ID, "bug")
	if err != nil {
		t.Fatalf("RemoveFromIssue() error: %v", err)
	}

	labels, _ := ls.ListForIssue(issue.ID)
	if len(labels) != 0 {
		t.Errorf("len = %d, want 0", len(labels))
	}
}
```

- [ ] **Step 3: Write relation store tests**

Create `internal/store/relation_test.go`:

```go
package store

import (
	"testing"

	"github.com/infinityflow/taskflow/internal/model"
)

func TestRelationStore_AddAndList(t *testing.T) {
	s := newTestStore(t)
	p := createTestProject(t, s)
	is := NewIssueStore(s)
	rs := NewRelationStore(s)

	i1, _ := is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "A"})
	i2, _ := is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "B"})

	rel, err := rs.Add(i1.ID, i2.ID, model.RelationBlocks)
	if err != nil {
		t.Fatalf("Add() error: %v", err)
	}
	if rel.Type != model.RelationBlocks {
		t.Errorf("Type = %q, want blocks", rel.Type)
	}

	list, err := rs.List(i1.ID)
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if len(list) != 1 {
		t.Errorf("len = %d, want 1", len(list))
	}
}

func TestRelationStore_Remove(t *testing.T) {
	s := newTestStore(t)
	p := createTestProject(t, s)
	is := NewIssueStore(s)
	rs := NewRelationStore(s)

	i1, _ := is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "A"})
	i2, _ := is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "B"})

	rel, _ := rs.Add(i1.ID, i2.ID, model.RelationBlocks)
	err := rs.Remove(rel.ID)
	if err != nil {
		t.Fatalf("Remove() error: %v", err)
	}

	list, _ := rs.List(i1.ID)
	if len(list) != 0 {
		t.Errorf("len = %d, want 0", len(list))
	}
}
```

- [ ] **Step 4: Implement comment store**

Create `internal/store/comment.go`:

```go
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
```

- [ ] **Step 5: Implement label store**

Create `internal/store/label.go`:

```go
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
```

- [ ] **Step 6: Implement relation store**

Create `internal/store/relation.go`:

```go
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
```

- [ ] **Step 7: Run all store tests**

```bash
go test -v ./internal/store/...
```

Expected: All PASS

- [ ] **Step 8: Commit**

```bash
git add internal/store/comment.go internal/store/comment_test.go \
       internal/store/label.go internal/store/label_test.go \
       internal/store/relation.go internal/store/relation_test.go
git commit -m "feat(store): add Comment, Label, Relation stores with tests"
```

---

### Task 7: CLI Output Formatter + Root Command

**Files:**
- Create: `internal/cli/output.go`
- Create: `internal/cli/root.go`

- [ ] **Step 1: Install Cobra and tablewriter**

```bash
go get github.com/spf13/cobra
go get github.com/olekukonez/tablewriter
```

- [ ] **Step 2: Create output formatter**

Create `internal/cli/output.go`:

```go
// [Input] 数据模型切片/单体 + 输出格式标志
// [Output] 格式化的终端输出（JSON/Table/Quiet）
// [Pos] CLI 层，统一输出格式化，支持 Agent（JSON）和人类（Table）
package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/olekukonez/tablewriter"
)

// OutputFormat 输出格式
type OutputFormat string

const (
	FormatTable OutputFormat = "table"
	FormatJSON  OutputFormat = "json"
	FormatQuiet OutputFormat = "quiet"
)

// Printer 输出打印器
type Printer struct {
	Format OutputFormat
	Writer io.Writer
}

// NewPrinter 创建 Printer（默认输出到 stdout）
func NewPrinter(format OutputFormat) *Printer {
	return &Printer{Format: format, Writer: os.Stdout}
}

// PrintJSON 输出 JSON 格式
func (p *Printer) PrintJSON(v any) error {
	enc := json.NewEncoder(p.Writer)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// PrintTable 输出表格格式
func (p *Printer) PrintTable(headers []string, rows [][]string) {
	table := tablewriter.NewWriter(p.Writer)
	table.SetHeader(headers)
	table.SetBorder(false)
	table.SetColumnSeparator("│")
	table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	table.AppendBulk(rows)
	table.Render()
}

// PrintQuiet 仅输出 ID（每行一个）
func (p *Printer) PrintQuiet(ids []string) {
	fmt.Fprintln(p.Writer, strings.Join(ids, "\n"))
}

// Print 根据格式分发输出
func (p *Printer) Print(jsonData any, headers []string, rows [][]string, ids []string) error {
	switch p.Format {
	case FormatJSON:
		return p.PrintJSON(jsonData)
	case FormatQuiet:
		p.PrintQuiet(ids)
		return nil
	default:
		p.PrintTable(headers, rows)
		return nil
	}
}
```

- [ ] **Step 3: Create root command**

Create `internal/cli/root.go`:

```go
// [Input] os.Args
// [Output] Cobra 命令树根节点 + 全局 flags（--json, --quiet, --db）
// [Pos] CLI 层入口，定义根命令和全局标志
package cli

import (
	"os"

	"github.com/infinityflow/taskflow/internal/store"
	"github.com/spf13/cobra"
)

var (
	flagJSON  bool
	flagQuiet bool
	flagDB    string
)

// NewRootCmd 创建根命令
func NewRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "taskflow",
		Short: "Terminal-native project management (CLI Linear)",
		Long:  "TaskFlow — a terminal-native project management tool inspired by Linear.",
	}

	root.PersistentFlags().BoolVar(&flagJSON, "json", false, "Output in JSON format")
	root.PersistentFlags().BoolVar(&flagQuiet, "quiet", false, "Output only IDs")
	root.PersistentFlags().StringVar(&flagDB, "db", "", "Database path (default: ~/.taskflow/taskflow.db)")

	return root
}

// GetOutputFormat 根据 flags 返回输出格式
func GetOutputFormat() OutputFormat {
	if flagJSON {
		return FormatJSON
	}
	if flagQuiet {
		return FormatQuiet
	}
	return FormatTable
}

// OpenStore 根据 flags 打开数据库
func OpenStore() (*store.Store, error) {
	dbPath := flagDB
	if dbPath == "" {
		dbPath = store.GetDBPath()
	}
	return store.New(dbPath)
}

// ResolveUser 解析 "me" 为实际用户名
func ResolveUser(input string) string {
	if input != "me" {
		return input
	}
	if u := os.Getenv("TASKFLOW_USER"); u != "" {
		return u
	}
	if u := os.Getenv("USER"); u != "" {
		return u
	}
	return "me"
}
```

- [ ] **Step 4: Update main.go to use Cobra**

Update `cmd/taskflow/main.go`:

```go
// [Input] CLI 参数、环境变量
// [Output] 启动 TUI 或执行 CLI 子命令
// [Pos] 程序入口，分发到 cli 或 tui 包
package main

import (
	"fmt"
	"os"

	"github.com/infinityflow/taskflow/internal/cli"
)

func main() {
	root := cli.NewRootCmd()
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

- [ ] **Step 5: Build and verify**

```bash
make build && ./bin/taskflow --help
```

Expected: Help text showing `taskflow` with `--json`, `--quiet`, `--db` flags

- [ ] **Step 6: Commit**

```bash
git add internal/cli/output.go internal/cli/root.go cmd/taskflow/main.go
git commit -m "feat(cli): add root command with output formatter"
```

---

### Task 8: CLI Project Subcommands

**Files:**
- Create: `internal/cli/project.go`

- [ ] **Step 1: Implement project subcommands**

Create `internal/cli/project.go`:

```go
// [Input] Cobra 命令行参数 + Store
// [Output] project list/create/show/update/delete 子命令
// [Pos] CLI 层，Project 命令组实现
package cli

import (
	"fmt"

	"github.com/infinityflow/taskflow/internal/model"
	"github.com/infinityflow/taskflow/internal/store"
	"github.com/spf13/cobra"
)

// NewProjectCmd 创建 project 命令组
func NewProjectCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "project",
		Short: "Manage projects",
	}

	cmd.AddCommand(
		newProjectListCmd(),
		newProjectCreateCmd(),
		newProjectShowCmd(),
		newProjectUpdateCmd(),
		newProjectDeleteCmd(),
	)
	return cmd
}

func newProjectListCmd() *cobra.Command {
	var status string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List projects",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			ps := store.NewProjectStore(s)
			projects, err := ps.List(status)
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())

			var headers = []string{"ID", "Name", "Status", "Description"}
			var rows [][]string
			var ids []string
			for _, p := range projects {
				rows = append(rows, []string{p.ID[:8], p.Name, string(p.Status), p.Description})
				ids = append(ids, p.ID)
			}

			return printer.Print(projects, headers, rows, ids)
		},
	}
	cmd.Flags().StringVar(&status, "status", "", "Filter by status (active/archived)")
	return cmd
}

func newProjectCreateCmd() *cobra.Command {
	var name, desc string
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a project",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			ps := store.NewProjectStore(s)
			p, err := ps.Create(name, desc)
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())
			if printer.Format == FormatQuiet {
				printer.PrintQuiet([]string{p.ID})
				return nil
			}
			return printer.PrintJSON(p)
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "Project name (required)")
	cmd.Flags().StringVar(&desc, "desc", "", "Project description")
	cmd.MarkFlagRequired("name")
	return cmd
}

func newProjectShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <id|name>",
		Short: "Show project details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			ps := store.NewProjectStore(s)

			// 先尝试按 ID 查找，再按名称
			p, err := ps.GetByID(args[0])
			if err != nil {
				p, err = ps.GetByName(args[0])
			}
			if err != nil {
				return fmt.Errorf("project not found: %s", args[0])
			}

			printer := NewPrinter(GetOutputFormat())
			if printer.Format == FormatTable {
				printer.PrintTable(
					[]string{"Field", "Value"},
					[][]string{
						{"ID", p.ID},
						{"Name", p.Name},
						{"Description", p.Description},
						{"Status", string(p.Status)},
						{"Created", p.CreatedAt.Format("2006-01-02 15:04")},
						{"Updated", p.UpdatedAt.Format("2006-01-02 15:04")},
					},
				)
				return nil
			}
			return printer.PrintJSON(p)
		},
	}
}

func newProjectUpdateCmd() *cobra.Command {
	var name, desc, status string
	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update a project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			ps := store.NewProjectStore(s)
			params := &store.ProjectUpdateParams{}
			if cmd.Flags().Changed("name") {
				params.Name = &name
			}
			if cmd.Flags().Changed("desc") {
				params.Description = &desc
			}
			if cmd.Flags().Changed("status") {
				params.Status = &status
			}

			p, err := ps.Update(args[0], params)
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())
			return printer.PrintJSON(p)
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "New name")
	cmd.Flags().StringVar(&desc, "desc", "", "New description")
	cmd.Flags().StringVar(&status, "status", "", "New status (active/archived)")
	return cmd
}

func newProjectDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			ps := store.NewProjectStore(s)
			if err := ps.Delete(args[0]); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Project %s deleted\n", args[0])
			return nil
		},
	}
}

func init() {
	// 将在 root.go 注册中调用
}

// projectRowFromModel 辅助函数：将 Project 转为表格行
func projectRowFromModel(p *model.Project) []string {
	return []string{p.ID[:8], p.Name, string(p.Status), p.Description}
}
```

- [ ] **Step 2: Register project command in root**

Edit `internal/cli/root.go`, add to `NewRootCmd()` before `return root`:

```go
	root.AddCommand(NewProjectCmd())
```

- [ ] **Step 3: Build and test CLI**

```bash
make build
./bin/taskflow project create --name "Sprint 1" --desc "First sprint" --json
./bin/taskflow project list --json
./bin/taskflow project list
```

Expected: JSON output for create, table output for list

- [ ] **Step 4: Commit**

```bash
git add internal/cli/project.go internal/cli/root.go
git commit -m "feat(cli): add project subcommands (list/create/show/update/delete)"
```

---

### Task 9: CLI Issue Subcommands

**Files:**
- Create: `internal/cli/issue.go`

- [ ] **Step 1: Implement issue subcommands**

Create `internal/cli/issue.go`:

```go
// [Input] Cobra 命令行参数 + Store
// [Output] issue list/create/show/update/move/delete 子命令
// [Pos] CLI 层，Issue 命令组实现
package cli

import (
	"fmt"
	"time"

	"github.com/infinityflow/taskflow/internal/model"
	"github.com/infinityflow/taskflow/internal/store"
	"github.com/spf13/cobra"
)

// NewIssueCmd 创建 issue 命令组
func NewIssueCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "issue",
		Short: "Manage issues",
	}

	cmd.AddCommand(
		newIssueListCmd(),
		newIssueCreateCmd(),
		newIssueShowCmd(),
		newIssueUpdateCmd(),
		newIssueMoveCmd(),
		newIssueDeleteCmd(),
	)
	return cmd
}

func newIssueListCmd() *cobra.Command {
	var project, status, assignee, priority, label string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List issues",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			// 解析 project ID（支持名称查找）
			projectID := project
			if projectID != "" {
				ps := store.NewProjectStore(s)
				p, err := ps.GetByID(projectID)
				if err != nil {
					p, err = ps.GetByName(projectID)
				}
				if err != nil {
					return fmt.Errorf("project not found: %s", projectID)
				}
				projectID = p.ID
			}

			is := store.NewIssueStore(s)
			resolvedAssignee := assignee
			if resolvedAssignee == "me" {
				resolvedAssignee = ResolveUser("me")
			}

			issues, err := is.List(&store.IssueListParams{
				ProjectID: projectID,
				Status:    status,
				Assignee:  resolvedAssignee,
				Priority:  priority,
				Label:     label,
			})
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())

			headers := []string{"ID", "Title", "Status", "Priority", "Assignee"}
			var rows [][]string
			var ids []string
			for _, i := range issues {
				rows = append(rows, []string{
					i.ShortID(), i.Title, string(i.Status), i.Priority.String(), i.Assignee,
				})
				ids = append(ids, i.ShortID())
			}

			return printer.Print(issues, headers, rows, ids)
		},
	}
	cmd.Flags().StringVar(&project, "project", "", "Filter by project (ID or name)")
	cmd.Flags().StringVar(&status, "status", "", "Filter by status")
	cmd.Flags().StringVar(&assignee, "assignee", "", "Filter by assignee (use 'me' for self)")
	cmd.Flags().StringVar(&priority, "priority", "", "Filter by priority")
	cmd.Flags().StringVar(&label, "label", "", "Filter by label")
	return cmd
}

func newIssueCreateCmd() *cobra.Command {
	var project, title, desc, priorityStr, assignee, parent, dueStr string
	var estimate int
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create an issue",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			// 解析项目
			ps := store.NewProjectStore(s)
			p, err := ps.GetByID(project)
			if err != nil {
				p, err = ps.GetByName(project)
			}
			if err != nil {
				return fmt.Errorf("project not found: %s", project)
			}

			// 解析优先级
			pri := model.PriorityNormal
			if cmd.Flags().Changed("priority") {
				pri, err = model.ParsePriority(priorityStr)
				if err != nil {
					return err
				}
			}

			// 解析 assignee
			resolvedAssignee := ""
			if cmd.Flags().Changed("assignee") {
				resolvedAssignee = ResolveUser(assignee)
			}

			// 解析父 Issue
			var parentID *string
			if cmd.Flags().Changed("parent") {
				is := store.NewIssueStore(s)
				parentIssue, err := is.Resolve(parent)
				if err != nil {
					return fmt.Errorf("parent issue not found: %s", parent)
				}
				parentID = &parentIssue.ID
			}

			// 解析截止日期
			var dueDate *time.Time
			if cmd.Flags().Changed("due") {
				t, err := time.Parse("2006-01-02", dueStr)
				if err != nil {
					return fmt.Errorf("invalid date format: %s (expected YYYY-MM-DD)", dueStr)
				}
				dueDate = &t
			}

			// 解析预估
			var est *int
			if cmd.Flags().Changed("estimate") {
				est = &estimate
			}

			is := store.NewIssueStore(s)
			issue, err := is.Create(&store.IssueCreateParams{
				ProjectID:   p.ID,
				Title:       title,
				Description: desc,
				Priority:    pri,
				Assignee:    resolvedAssignee,
				ParentID:    parentID,
				DueDate:     dueDate,
				Estimate:    est,
			})
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())
			if printer.Format == FormatQuiet {
				printer.PrintQuiet([]string{issue.ShortID()})
				return nil
			}
			return printer.PrintJSON(issue)
		},
	}
	cmd.Flags().StringVar(&project, "project", "", "Project (ID or name, required)")
	cmd.Flags().StringVar(&title, "title", "", "Issue title (required)")
	cmd.Flags().StringVar(&desc, "desc", "", "Issue description")
	cmd.Flags().StringVar(&priorityStr, "priority", "", "Priority (urgent/high/normal/low)")
	cmd.Flags().StringVar(&assignee, "assignee", "", "Assignee (use 'me' for self)")
	cmd.Flags().StringVar(&parent, "parent", "", "Parent issue (ID or TF-N)")
	cmd.Flags().StringVar(&dueStr, "due", "", "Due date (YYYY-MM-DD)")
	cmd.Flags().IntVar(&estimate, "estimate", 0, "Estimate (hours)")
	cmd.MarkFlagRequired("project")
	cmd.MarkFlagRequired("title")
	return cmd
}

func newIssueShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <id>",
		Short: "Show issue details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			is := store.NewIssueStore(s)
			issue, err := is.Resolve(args[0])
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())
			if printer.Format == FormatTable {
				rows := [][]string{
					{"ID", issue.ShortID()},
					{"UUID", issue.ID},
					{"Title", issue.Title},
					{"Status", string(issue.Status)},
					{"Priority", issue.Priority.String()},
					{"Assignee", issue.Assignee},
					{"Description", issue.Description},
				}
				if issue.DueDate != nil {
					rows = append(rows, []string{"Due Date", issue.DueDate.Format("2006-01-02")})
				}
				if issue.Estimate != nil {
					rows = append(rows, []string{"Estimate", fmt.Sprintf("%dh", *issue.Estimate)})
				}
				if issue.ParentID != nil {
					parentIssue, err := is.GetByID(*issue.ParentID)
					if err == nil {
						rows = append(rows, []string{"Parent", parentIssue.ShortID()})
					}
				}
				rows = append(rows, []string{"Created", issue.CreatedAt.Format("2006-01-02 15:04")})
				rows = append(rows, []string{"Updated", issue.UpdatedAt.Format("2006-01-02 15:04")})

				printer.PrintTable([]string{"Field", "Value"}, rows)
				return nil
			}
			return printer.PrintJSON(issue)
		},
	}
}

func newIssueUpdateCmd() *cobra.Command {
	var title, desc, priorityStr, assignee, dueStr string
	var estimate int
	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update an issue (use 'move' for status changes)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			is := store.NewIssueStore(s)
			issue, err := is.Resolve(args[0])
			if err != nil {
				return err
			}

			params := &store.IssueUpdateParams{}
			if cmd.Flags().Changed("title") {
				params.Title = &title
			}
			if cmd.Flags().Changed("desc") {
				params.Description = &desc
			}
			if cmd.Flags().Changed("priority") {
				p, err := model.ParsePriority(priorityStr)
				if err != nil {
					return err
				}
				params.Priority = &p
			}
			if cmd.Flags().Changed("assignee") {
				resolved := ResolveUser(assignee)
				params.Assignee = &resolved
			}
			if cmd.Flags().Changed("due") {
				t, err := time.Parse("2006-01-02", dueStr)
				if err != nil {
					return fmt.Errorf("invalid date format: %s", dueStr)
				}
				params.DueDate = &t
			}
			if cmd.Flags().Changed("estimate") {
				params.Estimate = &estimate
			}

			updated, err := is.Update(issue.ID, params)
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())
			return printer.PrintJSON(updated)
		},
	}
	cmd.Flags().StringVar(&title, "title", "", "New title")
	cmd.Flags().StringVar(&desc, "desc", "", "New description")
	cmd.Flags().StringVar(&priorityStr, "priority", "", "New priority")
	cmd.Flags().StringVar(&assignee, "assignee", "", "New assignee")
	cmd.Flags().StringVar(&dueStr, "due", "", "New due date (YYYY-MM-DD)")
	cmd.Flags().IntVar(&estimate, "estimate", 0, "New estimate (hours)")
	return cmd
}

func newIssueMoveCmd() *cobra.Command {
	var status string
	cmd := &cobra.Command{
		Use:   "move <id>",
		Short: "Move issue to a new status (with state machine validation)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			is := store.NewIssueStore(s)
			issue, err := is.Resolve(args[0])
			if err != nil {
				return err
			}

			target, err := model.ParseIssueStatus(status)
			if err != nil {
				return err
			}

			updated, err := is.Move(issue.ID, target)
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())
			return printer.PrintJSON(updated)
		},
	}
	cmd.Flags().StringVar(&status, "status", "", "Target status (required)")
	cmd.MarkFlagRequired("status")
	return cmd
}

func newIssueDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete an issue",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			is := store.NewIssueStore(s)
			issue, err := is.Resolve(args[0])
			if err != nil {
				return err
			}

			if err := is.Delete(issue.ID); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Issue %s deleted\n", issue.ShortID())
			return nil
		},
	}
}
```

- [ ] **Step 2: Register issue command in root**

Edit `internal/cli/root.go`, add to `NewRootCmd()`:

```go
	root.AddCommand(NewIssueCmd())
```

- [ ] **Step 3: Build and test CLI end-to-end**

```bash
make build
./bin/taskflow project create --name "Test" --json
./bin/taskflow issue create --project Test --title "Fix bug" --priority high --json
./bin/taskflow issue list --project Test --json
./bin/taskflow issue move TF-1 --status todo --json
./bin/taskflow issue show TF-1
```

Expected: All commands produce correct output

- [ ] **Step 4: Commit**

```bash
git add internal/cli/issue.go internal/cli/root.go
git commit -m "feat(cli): add issue subcommands with state machine enforcement"
```

---

### Task 10: CLI Comment, Label, Relation Subcommands

**Files:**
- Create: `internal/cli/comment.go`
- Create: `internal/cli/label.go`
- Create: `internal/cli/relation.go`

- [ ] **Step 1: Implement comment subcommands**

Create `internal/cli/comment.go`:

```go
// [Input] Cobra 命令行参数 + Store
// [Output] comment add/list 子命令
// [Pos] CLI 层，Comment 命令组实现
package cli

import (
	"github.com/infinityflow/taskflow/internal/store"
	"github.com/spf13/cobra"
)

// NewCommentCmd 创建 comment 命令组
func NewCommentCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "comment",
		Short: "Manage comments",
	}
	cmd.AddCommand(newCommentAddCmd(), newCommentListCmd())
	return cmd
}

func newCommentAddCmd() *cobra.Command {
	var issueID, body, author string
	cmd := &cobra.Command{
		Use:   "add",
		Short: "Add a comment to an issue",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			is := store.NewIssueStore(s)
			issue, err := is.Resolve(issueID)
			if err != nil {
				return err
			}

			resolvedAuthor := ResolveUser(author)
			cs := store.NewCommentStore(s)
			c, err := cs.Add(issue.ID, body, resolvedAuthor)
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())
			return printer.PrintJSON(c)
		},
	}
	cmd.Flags().StringVar(&issueID, "issue", "", "Issue ID or TF-N (required)")
	cmd.Flags().StringVar(&body, "body", "", "Comment body (required)")
	cmd.Flags().StringVar(&author, "author", "me", "Author")
	cmd.MarkFlagRequired("issue")
	cmd.MarkFlagRequired("body")
	return cmd
}

func newCommentListCmd() *cobra.Command {
	var issueID string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List comments for an issue",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			is := store.NewIssueStore(s)
			issue, err := is.Resolve(issueID)
			if err != nil {
				return err
			}

			cs := store.NewCommentStore(s)
			comments, err := cs.List(issue.ID)
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())
			headers := []string{"Author", "Body", "Created"}
			var rows [][]string
			var ids []string
			for _, c := range comments {
				rows = append(rows, []string{c.Author, c.Body, c.CreatedAt.Format("01-02 15:04")})
				ids = append(ids, c.ID)
			}
			return printer.Print(comments, headers, rows, ids)
		},
	}
	cmd.Flags().StringVar(&issueID, "issue", "", "Issue ID or TF-N (required)")
	cmd.MarkFlagRequired("issue")
	return cmd
}
```

- [ ] **Step 2: Implement label subcommands**

Create `internal/cli/label.go`:

```go
// [Input] Cobra 命令行参数 + Store
// [Output] label create/list/add/remove 子命令
// [Pos] CLI 层，Label 命令组实现
package cli

import (
	"fmt"

	"github.com/infinityflow/taskflow/internal/store"
	"github.com/spf13/cobra"
)

// NewLabelCmd 创建 label 命令组
func NewLabelCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "label",
		Short: "Manage labels",
	}
	cmd.AddCommand(
		newLabelCreateCmd(),
		newLabelListCmd(),
		newLabelAddCmd(),
		newLabelRemoveCmd(),
	)
	return cmd
}

func newLabelCreateCmd() *cobra.Command {
	var name, color string
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a label",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			ls := store.NewLabelStore(s)
			l, err := ls.Create(name, color)
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())
			return printer.PrintJSON(l)
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "Label name (required)")
	cmd.Flags().StringVar(&color, "color", "", "Label color (hex)")
	cmd.MarkFlagRequired("name")
	return cmd
}

func newLabelListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all labels",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			ls := store.NewLabelStore(s)
			labels, err := ls.List()
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())
			headers := []string{"Name", "Color"}
			var rows [][]string
			var ids []string
			for _, l := range labels {
				rows = append(rows, []string{l.Name, l.Color})
				ids = append(ids, l.ID)
			}
			return printer.Print(labels, headers, rows, ids)
		},
	}
}

func newLabelAddCmd() *cobra.Command {
	var issueID, name string
	cmd := &cobra.Command{
		Use:   "add",
		Short: "Add a label to an issue",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			is := store.NewIssueStore(s)
			issue, err := is.Resolve(issueID)
			if err != nil {
				return err
			}

			ls := store.NewLabelStore(s)
			if err := ls.AddToIssue(issue.ID, name); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Label %q added to %s\n", name, issue.ShortID())
			return nil
		},
	}
	cmd.Flags().StringVar(&issueID, "issue", "", "Issue ID or TF-N (required)")
	cmd.Flags().StringVar(&name, "name", "", "Label name (required)")
	cmd.MarkFlagRequired("issue")
	cmd.MarkFlagRequired("name")
	return cmd
}

func newLabelRemoveCmd() *cobra.Command {
	var issueID, name string
	cmd := &cobra.Command{
		Use:   "remove",
		Short: "Remove a label from an issue",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			is := store.NewIssueStore(s)
			issue, err := is.Resolve(issueID)
			if err != nil {
				return err
			}

			ls := store.NewLabelStore(s)
			if err := ls.RemoveFromIssue(issue.ID, name); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Label %q removed from %s\n", name, issue.ShortID())
			return nil
		},
	}
	cmd.Flags().StringVar(&issueID, "issue", "", "Issue ID or TF-N (required)")
	cmd.Flags().StringVar(&name, "name", "", "Label name (required)")
	cmd.MarkFlagRequired("issue")
	cmd.MarkFlagRequired("name")
	return cmd
}
```

- [ ] **Step 3: Implement relation subcommands**

Create `internal/cli/relation.go`:

```go
// [Input] Cobra 命令行参数 + Store
// [Output] relation add/list/remove 子命令
// [Pos] CLI 层，Relation 命令组实现
package cli

import (
	"fmt"

	"github.com/infinityflow/taskflow/internal/model"
	"github.com/infinityflow/taskflow/internal/store"
	"github.com/spf13/cobra"
)

// NewRelationCmd 创建 relation 命令组
func NewRelationCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "relation",
		Short: "Manage issue relations",
	}
	cmd.AddCommand(
		newRelationAddCmd(),
		newRelationListCmd(),
		newRelationRemoveCmd(),
	)
	return cmd
}

func newRelationAddCmd() *cobra.Command {
	var source, target, relType string
	cmd := &cobra.Command{
		Use:   "add",
		Short: "Add a relation between issues",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			is := store.NewIssueStore(s)
			srcIssue, err := is.Resolve(source)
			if err != nil {
				return fmt.Errorf("source issue: %w", err)
			}
			tgtIssue, err := is.Resolve(target)
			if err != nil {
				return fmt.Errorf("target issue: %w", err)
			}

			rt, err := model.ParseRelationType(relType)
			if err != nil {
				return err
			}

			rs := store.NewRelationStore(s)
			rel, err := rs.Add(srcIssue.ID, tgtIssue.ID, rt)
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())
			return printer.PrintJSON(rel)
		},
	}
	cmd.Flags().StringVar(&source, "source", "", "Source issue (ID or TF-N, required)")
	cmd.Flags().StringVar(&target, "target", "", "Target issue (ID or TF-N, required)")
	cmd.Flags().StringVar(&relType, "type", "", "Relation type: blocks/related/duplicate (required)")
	cmd.MarkFlagRequired("source")
	cmd.MarkFlagRequired("target")
	cmd.MarkFlagRequired("type")
	return cmd
}

func newRelationListCmd() *cobra.Command {
	var issueID string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List relations for an issue",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			is := store.NewIssueStore(s)
			issue, err := is.Resolve(issueID)
			if err != nil {
				return err
			}

			rs := store.NewRelationStore(s)
			relations, err := rs.List(issue.ID)
			if err != nil {
				return err
			}

			printer := NewPrinter(GetOutputFormat())
			headers := []string{"ID", "Source", "Target", "Type"}
			var rows [][]string
			var ids []string
			for _, r := range relations {
				// 将 UUID 解析为短 ID
				srcShort := r.SourceID[:8]
				tgtShort := r.TargetID[:8]
				if src, err := is.GetByID(r.SourceID); err == nil {
					srcShort = src.ShortID()
				}
				if tgt, err := is.GetByID(r.TargetID); err == nil {
					tgtShort = tgt.ShortID()
				}
				rows = append(rows, []string{r.ID[:8], srcShort, tgtShort, string(r.Type)})
				ids = append(ids, r.ID)
			}
			return printer.Print(relations, headers, rows, ids)
		},
	}
	cmd.Flags().StringVar(&issueID, "issue", "", "Issue ID or TF-N (required)")
	cmd.MarkFlagRequired("issue")
	return cmd
}

func newRelationRemoveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "remove <relation-id>",
		Short: "Remove a relation",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := OpenStore()
			if err != nil {
				return err
			}
			defer s.Close()

			rs := store.NewRelationStore(s)
			if err := rs.Remove(args[0]); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Relation %s removed\n", args[0])
			return nil
		},
	}
}
```

- [ ] **Step 4: Register all new commands in root**

Edit `internal/cli/root.go`, add to `NewRootCmd()`:

```go
	root.AddCommand(NewCommentCmd())
	root.AddCommand(NewLabelCmd())
	root.AddCommand(NewRelationCmd())
```

- [ ] **Step 5: Build and verify**

```bash
make build
./bin/taskflow --help
./bin/taskflow comment --help
./bin/taskflow label --help
./bin/taskflow relation --help
```

Expected: All subcommands visible in help

- [ ] **Step 6: Commit**

```bash
git add internal/cli/comment.go internal/cli/label.go internal/cli/relation.go internal/cli/root.go
git commit -m "feat(cli): add comment, label, relation subcommands"
```

---

### Task 11: TUI Styles + App Shell

**Files:**
- Create: `internal/tui/styles.go`
- Create: `internal/tui/app.go`

- [ ] **Step 1: Install Bubble Tea dependencies**

```bash
go get github.com/charmbracelet/bubbletea
go get github.com/charmbracelet/lipgloss
go get github.com/charmbracelet/bubbles
```

- [ ] **Step 2: Create styles**

Create `internal/tui/styles.go`:

```go
// [Input] 无外部依赖
// [Output] 全局 Lip Gloss 样式常量，供所有 TUI 视图使用
// [Pos] TUI 层，统一视觉风格定义
package tui

import "github.com/charmbracelet/lipgloss"

var (
	// 颜色
	colorPrimary   = lipgloss.Color("#7C3AED") // 紫色，类似 Linear
	colorSecondary = lipgloss.Color("#6366F1")
	colorSuccess   = lipgloss.Color("#10B981")
	colorWarning   = lipgloss.Color("#F59E0B")
	colorDanger    = lipgloss.Color("#EF4444")
	colorMuted     = lipgloss.Color("#6B7280")
	colorBg        = lipgloss.Color("#1F2937")
	colorFg        = lipgloss.Color("#F9FAFB")

	// 状态颜色映射
	StatusColors = map[string]lipgloss.Color{
		"backlog":     lipgloss.Color("#6B7280"),
		"todo":        lipgloss.Color("#3B82F6"),
		"in_progress": lipgloss.Color("#F59E0B"),
		"done":        lipgloss.Color("#10B981"),
		"canceled":    lipgloss.Color("#EF4444"),
	}

	// 优先级颜色映射
	PriorityColors = map[int]lipgloss.Color{
		0: lipgloss.Color("#6B7280"), // None
		1: lipgloss.Color("#EF4444"), // Urgent
		2: lipgloss.Color("#F59E0B"), // High
		3: lipgloss.Color("#3B82F6"), // Normal
		4: lipgloss.Color("#6B7280"), // Low
	}

	// 基础样式
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorPrimary).
			MarginBottom(1)

	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorFg).
			Background(colorPrimary).
			Padding(0, 1)

	footerStyle = lipgloss.NewStyle().
			Foreground(colorMuted).
			MarginTop(1)

	selectedStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorFg).
			Background(colorSecondary)

	normalStyle = lipgloss.NewStyle().
			Foreground(colorFg)

	mutedStyle = lipgloss.NewStyle().
			Foreground(colorMuted)

	// 看板列样式
	columnStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(0, 1).
			MarginRight(1)

	// Issue 卡片样式
	cardStyle = lipgloss.NewStyle().
			Padding(0, 1).
			MarginBottom(0)

	activeCardStyle = lipgloss.NewStyle().
			Padding(0, 1).
			MarginBottom(0).
			Bold(true).
			Background(lipgloss.Color("#374151"))
)
```

- [ ] **Step 3: Create app shell**

Create `internal/tui/app.go`:

```go
// [Input] Store 实例
// [Output] Bubble Tea 主 Model，管理视图切换和全局状态
// [Pos] TUI 层入口，Elm 架构 Model-View-Update 主循环
package tui

import (
	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/infinityflow/taskflow/internal/store"
)

// ViewType 当前活跃视图
type ViewType int

const (
	ViewProjects ViewType = iota
	ViewBoard
	ViewList
	ViewDetail
)

// App 主 TUI Model
type App struct {
	store       *store.Store
	activeView  ViewType
	width       int
	height      int
	projectView ProjectsModel
	boardView   BoardModel
	listView    ListView
	detailView  DetailModel
	// 当前选中的项目 ID
	currentProjectID string
	// 当前选中的 Issue ID
	currentIssueID string
}

// NewApp 创建主 TUI 应用
func NewApp(s *store.Store) *App {
	return &App{
		store:      s,
		activeView: ViewProjects,
	}
}

// Init 初始化（Bubble Tea 接口）
func (a *App) Init() tea.Cmd {
	return a.projectView.Init(a.store)
}

// Update 处理消息（Bubble Tea 接口）
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		return a, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return a, tea.Quit
		case "1":
			a.activeView = ViewProjects
			return a, a.projectView.Init(a.store)
		case "2":
			if a.currentProjectID != "" {
				a.activeView = ViewBoard
				return a, a.boardView.Init(a.store, a.currentProjectID)
			}
			return a, nil
		case "3":
			if a.currentProjectID != "" {
				a.activeView = ViewList
				return a, a.listView.Init(a.store, a.currentProjectID)
			}
			return a, nil
		case "4":
			if a.currentIssueID != "" {
				a.activeView = ViewDetail
				return a, a.detailView.Init(a.store, a.currentIssueID)
			}
			return a, nil
		}
	// 自定义消息：选中项目
	case SelectProjectMsg:
		a.currentProjectID = msg.ProjectID
		a.activeView = ViewBoard
		return a, a.boardView.Init(a.store, a.currentProjectID)
	// 自定义消息：选中 Issue
	case SelectIssueMsg:
		a.currentIssueID = msg.IssueID
		a.activeView = ViewDetail
		return a, a.detailView.Init(a.store, a.currentIssueID)
	}

	// 分发到活跃视图
	var cmd tea.Cmd
	switch a.activeView {
	case ViewProjects:
		cmd = a.projectView.Update(msg)
	case ViewBoard:
		cmd = a.boardView.Update(msg)
	case ViewList:
		cmd = a.listView.Update(msg)
	case ViewDetail:
		cmd = a.detailView.Update(msg)
	}
	return a, cmd
}

// View 渲染（Bubble Tea 接口）
func (a *App) View() string {
	header := a.renderHeader()
	footer := a.renderFooter()

	// 内容区高度 = 总高度 - header - footer - 边距
	contentHeight := a.height - 4

	var content string
	switch a.activeView {
	case ViewProjects:
		content = a.projectView.View(a.width, contentHeight)
	case ViewBoard:
		content = a.boardView.View(a.width, contentHeight)
	case ViewList:
		content = a.listView.View(a.width, contentHeight)
	case ViewDetail:
		content = a.detailView.View(a.width, contentHeight)
	}

	return lipgloss.JoinVertical(lipgloss.Left, header, content, footer)
}

func (a *App) renderHeader() string {
	tabs := []struct {
		label  string
		key    string
		active bool
	}{
		{"Projects", "1", a.activeView == ViewProjects},
		{"Board", "2", a.activeView == ViewBoard},
		{"List", "3", a.activeView == ViewList},
		{"Detail", "4", a.activeView == ViewDetail},
	}

	var parts []string
	for _, tab := range tabs {
		style := mutedStyle
		if tab.active {
			style = headerStyle
		}
		parts = append(parts, style.Render("["+tab.key+"]"+tab.label))
	}
	parts = append(parts, mutedStyle.Render("[q]Quit"))

	return lipgloss.JoinHorizontal(lipgloss.Top, parts...)
}

func (a *App) renderFooter() string {
	return footerStyle.Render("↑↓ Navigate │ Enter:Open │ /:Search │ c:Create │ ?:Help")
}

// --- 自定义消息类型 ---

// SelectProjectMsg 选中项目
type SelectProjectMsg struct{ ProjectID string }

// SelectIssueMsg 选中 Issue
type SelectIssueMsg struct{ IssueID string }

// RefreshMsg 刷新当前视图
type RefreshMsg struct{}
```

- [ ] **Step 4: Commit**

```bash
git add internal/tui/styles.go internal/tui/app.go
git commit -m "feat(tui): add styles and app shell with view routing"
```

---

### Task 12: TUI Projects View

**Files:**
- Create: `internal/tui/projects.go`

- [ ] **Step 1: Implement projects view**

Create `internal/tui/projects.go`:

```go
// [Input] Store（加载项目列表）
// [Output] ProjectsModel，显示项目列表，支持选中进入看板
// [Pos] TUI 层，Projects 列表视图
package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/infinityflow/taskflow/internal/model"
	"github.com/infinityflow/taskflow/internal/store"
)

// ProjectsModel 项目列表视图
type ProjectsModel struct {
	store    *store.Store
	projects []*model.Project
	cursor   int
	err      error
}

type projectsLoadedMsg struct {
	projects []*model.Project
	err      error
}

// Init 初始化：加载项目列表
func (m *ProjectsModel) Init(s *store.Store) tea.Cmd {
	m.store = s
	return func() tea.Msg {
		ps := store.NewProjectStore(s)
		projects, err := ps.List("")
		return projectsLoadedMsg{projects: projects, err: err}
	}
}

// Update 处理消息
func (m *ProjectsModel) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case projectsLoadedMsg:
		m.projects = msg.projects
		m.err = msg.err
		m.cursor = 0
		return nil

	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.projects)-1 {
				m.cursor++
			}
		case "enter":
			if len(m.projects) > 0 {
				return func() tea.Msg {
					return SelectProjectMsg{ProjectID: m.projects[m.cursor].ID}
				}
			}
		}
	}
	return nil
}

// View 渲染项目列表
func (m *ProjectsModel) View(width, height int) string {
	if m.err != nil {
		return mutedStyle.Render(fmt.Sprintf("Error: %v", m.err))
	}
	if len(m.projects) == 0 {
		return mutedStyle.Render("No projects. Press 'c' to create one.")
	}

	var rows []string
	for i, p := range m.projects {
		style := normalStyle
		prefix := "  "
		if i == m.cursor {
			style = selectedStyle
			prefix = "> "
		}

		statusColor, ok := StatusColors[string(p.Status)]
		if !ok {
			statusColor = colorMuted
		}
		statusBadge := lipgloss.NewStyle().Foreground(statusColor).Render(string(p.Status))

		line := fmt.Sprintf("%s%-30s %s  %s", prefix, p.Name, statusBadge, p.Description)
		rows = append(rows, style.Render(line))
	}

	title := titleStyle.Render("Projects")
	content := lipgloss.JoinVertical(lipgloss.Left, rows...)
	return lipgloss.JoinVertical(lipgloss.Left, title, content)
}
```

- [ ] **Step 2: Commit**

```bash
git add internal/tui/projects.go
git commit -m "feat(tui): add Projects list view"
```

---

### Task 13: TUI Board View (Kanban)

**Files:**
- Create: `internal/tui/board.go`

- [ ] **Step 1: Implement board view**

Create `internal/tui/board.go`:

```go
// [Input] Store + 当前项目 ID
// [Output] BoardModel，水平分栏看板，按状态分5列
// [Pos] TUI 层，Board 看板视图（核心视图）
package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/infinityflow/taskflow/internal/model"
	"github.com/infinityflow/taskflow/internal/store"
)

// BoardModel 看板视图
type BoardModel struct {
	store     *store.Store
	projectID string
	columns   []boardColumn
	activeCol int // 当前焦点列
	err       error
}

type boardColumn struct {
	status model.IssueStatus
	issues []*model.Issue
	cursor int // 列内焦点行
}

type boardLoadedMsg struct {
	columns []boardColumn
	err     error
}

// Init 初始化：按状态分组加载 Issue
func (m *BoardModel) Init(s *store.Store, projectID string) tea.Cmd {
	m.store = s
	m.projectID = projectID
	return func() tea.Msg {
		is := store.NewIssueStore(s)
		var columns []boardColumn
		for _, status := range model.AllIssueStatuses {
			issues, err := is.List(&store.IssueListParams{
				ProjectID: projectID,
				Status:    string(status),
			})
			if err != nil {
				return boardLoadedMsg{err: err}
			}
			columns = append(columns, boardColumn{status: status, issues: issues})
		}
		return boardLoadedMsg{columns: columns}
	}
}

// Update 处理消息
func (m *BoardModel) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case boardLoadedMsg:
		m.columns = msg.columns
		m.err = msg.err
		m.activeCol = 0
		return nil

	case tea.KeyMsg:
		switch msg.String() {
		case "left", "h":
			if m.activeCol > 0 {
				m.activeCol--
			}
		case "right", "l":
			if m.activeCol < len(m.columns)-1 {
				m.activeCol++
			}
		case "up", "k":
			col := &m.columns[m.activeCol]
			if col.cursor > 0 {
				col.cursor--
			}
		case "down", "j":
			col := &m.columns[m.activeCol]
			if col.cursor < len(col.issues)-1 {
				col.cursor++
			}
		case "enter":
			col := m.columns[m.activeCol]
			if len(col.issues) > 0 {
				issueID := col.issues[col.cursor].ID
				return func() tea.Msg {
					return SelectIssueMsg{IssueID: issueID}
				}
			}
		case "s":
			// 状态切换：弹出合法目标选择
			return m.moveIssue()
		}
	case RefreshMsg:
		return m.Init(m.store, m.projectID)
	}
	return nil
}

// moveIssue 将当前选中 Issue 移动到下一个合法状态
func (m *BoardModel) moveIssue() tea.Cmd {
	col := m.columns[m.activeCol]
	if len(col.issues) == 0 {
		return nil
	}

	issue := col.issues[col.cursor]
	targets := issue.Status.ValidTargets()
	if len(targets) == 0 {
		return nil
	}

	// 简化：移动到第一个合法目标（后续可扩展为选择菜单）
	target := targets[0]

	return func() tea.Msg {
		is := store.NewIssueStore(m.store)
		is.Move(issue.ID, target)
		return RefreshMsg{}
	}
}

// View 渲染看板
func (m *BoardModel) View(width, height int) string {
	if m.err != nil {
		return mutedStyle.Render(fmt.Sprintf("Error: %v", m.err))
	}
	if len(m.columns) == 0 {
		return mutedStyle.Render("Loading...")
	}

	numCols := len(m.columns)
	colWidth := (width - numCols*2) / numCols
	if colWidth < 20 {
		colWidth = 20
	}

	var renderedCols []string
	for i, col := range m.columns {
		renderedCols = append(renderedCols, m.renderColumn(col, i == m.activeCol, colWidth, height-4))
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, renderedCols...)
}

func (m *BoardModel) renderColumn(col boardColumn, active bool, width, height int) string {
	// 列头
	statusColor := StatusColors[string(col.status)]
	headerText := fmt.Sprintf(" %s (%d)", col.status, len(col.issues))
	header := lipgloss.NewStyle().
		Bold(true).
		Foreground(statusColor).
		Width(width).
		Render(headerText)

	// Issue 卡片
	var cards []string
	for i, issue := range col.issues {
		style := cardStyle.Width(width - 2)
		if active && i == col.cursor {
			style = activeCardStyle.Width(width - 2)
		}

		priMark := ""
		if issue.Priority <= 2 && issue.Priority > 0 {
			priColor := PriorityColors[int(issue.Priority)]
			priMark = lipgloss.NewStyle().Foreground(priColor).Render("●") + " "
		}

		title := issue.Title
		if len(title) > width-10 {
			title = title[:width-13] + "..."
		}

		card := fmt.Sprintf("%s%s %s", priMark, mutedStyle.Render(issue.ShortID()), title)
		cards = append(cards, style.Render(card))
	}

	if len(cards) == 0 {
		cards = append(cards, mutedStyle.Width(width-2).Render("  (empty)"))
	}

	content := lipgloss.JoinVertical(lipgloss.Left, cards...)

	// 列容器
	borderColor := colorMuted
	if active {
		borderColor = statusColor
	}

	return columnStyle.
		BorderForeground(borderColor).
		Width(width).
		Height(height).
		Render(lipgloss.JoinVertical(lipgloss.Left,
			header,
			strings.Repeat("─", width-2),
			content,
		))
}
```

- [ ] **Step 2: Commit**

```bash
git add internal/tui/board.go
git commit -m "feat(tui): add Board kanban view with status columns"
```

---

### Task 14: TUI List View + Detail View

**Files:**
- Create: `internal/tui/list.go`
- Create: `internal/tui/detail.go`
- Create: `internal/tui/editor.go`

- [ ] **Step 1: Implement list view**

Create `internal/tui/list.go`:

```go
// [Input] Store + 当前项目 ID
// [Output] ListView，按状态分组的紧凑列表
// [Pos] TUI 层，List 列表视图
package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/infinityflow/taskflow/internal/model"
	"github.com/infinityflow/taskflow/internal/store"
)

// ListView 列表视图
type ListView struct {
	store     *store.Store
	projectID string
	issues    []*model.Issue
	cursor    int
	err       error
}

type listLoadedMsg struct {
	issues []*model.Issue
	err    error
}

// Init 初始化
func (m *ListView) Init(s *store.Store, projectID string) tea.Cmd {
	m.store = s
	m.projectID = projectID
	return func() tea.Msg {
		is := store.NewIssueStore(s)
		issues, err := is.List(&store.IssueListParams{ProjectID: projectID})
		return listLoadedMsg{issues: issues, err: err}
	}
}

// Update 处理消息
func (m *ListView) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case listLoadedMsg:
		m.issues = msg.issues
		m.err = msg.err
		m.cursor = 0
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.issues)-1 {
				m.cursor++
			}
		case "enter":
			if len(m.issues) > 0 {
				id := m.issues[m.cursor].ID
				return func() tea.Msg {
					return SelectIssueMsg{IssueID: id}
				}
			}
		}
	}
	return nil
}

// View 渲染列表
func (m *ListView) View(width, height int) string {
	if m.err != nil {
		return mutedStyle.Render(fmt.Sprintf("Error: %v", m.err))
	}
	if len(m.issues) == 0 {
		return mutedStyle.Render("No issues.")
	}

	// 按状态分组
	grouped := make(map[model.IssueStatus][]*model.Issue)
	for _, i := range m.issues {
		grouped[i.Status] = append(grouped[i.Status], i)
	}

	var lines []string
	globalIdx := 0
	for _, status := range model.AllIssueStatuses {
		issues := grouped[status]
		if len(issues) == 0 {
			continue
		}

		statusColor := StatusColors[string(status)]
		header := lipgloss.NewStyle().Bold(true).Foreground(statusColor).
			Render(fmt.Sprintf("── %s (%d) ──", status, len(issues)))
		lines = append(lines, header)

		for _, issue := range issues {
			style := normalStyle
			prefix := "  "
			if globalIdx == m.cursor {
				style = selectedStyle
				prefix = "> "
			}

			priMark := ""
			if issue.Priority <= 2 && issue.Priority > 0 {
				priColor := PriorityColors[int(issue.Priority)]
				priMark = lipgloss.NewStyle().Foreground(priColor).Render("●") + " "
			}

			assignee := ""
			if issue.Assignee != "" {
				assignee = mutedStyle.Render(" @" + issue.Assignee)
			}

			line := fmt.Sprintf("%s%s%s %s%s",
				prefix, priMark, mutedStyle.Render(issue.ShortID()), issue.Title, assignee)
			lines = append(lines, style.Render(line))
			globalIdx++
		}
		lines = append(lines, "")
	}

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}
```

- [ ] **Step 2: Implement detail view**

Create `internal/tui/detail.go`:

```go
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
```

- [ ] **Step 3: Create placeholder editor**

Create `internal/tui/editor.go`:

```go
// [Input] Store + 编辑上下文
// [Output] EditorModel，创建/编辑 Issue 的表单
// [Pos] TUI 层，表单编辑组件（后续迭代完善）
package tui

// EditorModel 编辑器组件（后续 Task 实现交互式表单）
// 当前版本通过 CLI 子命令创建/编辑 Issue
type EditorModel struct{}
```

- [ ] **Step 4: Commit**

```bash
git add internal/tui/list.go internal/tui/detail.go internal/tui/editor.go
git commit -m "feat(tui): add List, Detail, Editor views"
```

---

### Task 15: Wire TUI to Main + Integration Test

**Files:**
- Modify: `internal/cli/root.go`
- Modify: `cmd/taskflow/main.go`

- [ ] **Step 1: Add TUI launch to root command**

Edit `internal/cli/root.go` — set `RunE` on root command to launch TUI when no subcommand:

```go
// 在 NewRootCmd 中添加 RunE
	root.RunE = func(cmd *cobra.Command, args []string) error {
		// 无子命令时启动 TUI
		s, err := OpenStore()
		if err != nil {
			return err
		}
		defer s.Close()

		app := tui.NewApp(s)
		p := tea.NewProgram(app, tea.WithAltScreen())
		_, err = p.Run()
		return err
	}
```

Add import for `tui` package and `tea`:

```go
import (
	// ...existing imports...
	tea "github.com/charmbracelet/bubbletea"
	"github.com/infinityflow/taskflow/internal/tui"
)
```

- [ ] **Step 2: Build and verify all modes**

```bash
make build

# CLI 模式验证
./bin/taskflow project create --name "E2E Test" --json
./bin/taskflow issue create --project "E2E Test" --title "First issue" --priority high --json
./bin/taskflow issue create --project "E2E Test" --title "Second issue" --json
./bin/taskflow issue move TF-1 --status todo --json
./bin/taskflow issue list --project "E2E Test"
./bin/taskflow comment add --issue TF-1 --body "Testing comments" --json
./bin/taskflow label create --name "bug" --color "#ff0000" --json
./bin/taskflow label add --issue TF-1 --name "bug"
./bin/taskflow issue show TF-1

# TUI 模式验证（手动检查）
echo "Run './bin/taskflow' to verify TUI launches correctly"
```

- [ ] **Step 3: Run all tests**

```bash
go test -v -race ./...
```

Expected: All PASS

- [ ] **Step 4: Commit**

```bash
git add internal/cli/root.go cmd/taskflow/main.go
git commit -m "feat: wire TUI launch to root command, complete CLI+TUI integration"
```

---

### Task 16: taskflow-skill Files

**Files:**
- Create: `.claude/skills/taskflow/skill.md`
- Create: `.claude/skills/taskflow/commands.md`
- Create: `.claude/skills/taskflow/workflows.md`

- [ ] **Step 1: Create skill.md**

Create `.claude/skills/taskflow/skill.md`:

````markdown
---
name: taskflow
description: Manage projects and issues via TaskFlow CLI
trigger: When user mentions tasks, issues, projects, kanban, progress tracking, sprint planning
---

# TaskFlow — Task Management Skill

You have access to `taskflow`, a local CLI project management tool.

## Capabilities

- Create, list, update, delete **Projects**
- Create, list, update, move, delete **Issues** (with sub-issues)
- Manage **Labels**, **Comments**, and **Relations** between issues
- Track issue status: `backlog → todo → in_progress → done` (or `canceled`)

## Rules

1. Always use `--json` flag for parsing output
2. Status transitions follow a state machine — use `taskflow issue move` (not `update --status`)
3. Issue IDs use `TF-N` format (e.g., `TF-42`)
4. `--assignee me` resolves to `$TASKFLOW_USER` or system username
5. Confirm before deleting

## Quick Reference

```bash
# Projects
taskflow project list --json
taskflow project create --name "Name" --json
taskflow project show <id|name> --json

# Issues
taskflow issue list --project <name> --json
taskflow issue create --project <name> --title "Title" [--priority high] [--assignee me] --json
taskflow issue show <TF-N> --json
taskflow issue move <TF-N> --status <target> --json
taskflow issue update <TF-N> --title "New" --json

# Comments
taskflow comment add --issue <TF-N> --body "text" --json
taskflow comment list --issue <TF-N> --json

# Labels
taskflow label create --name "bug" --json
taskflow label add --issue <TF-N> --name "bug"

# Relations
taskflow relation add --source <TF-N> --target <TF-N> --type blocks --json
```

See [commands.md](commands.md) for full reference and [workflows.md](workflows.md) for common patterns.
````

- [ ] **Step 2: Create commands.md**

Create `.claude/skills/taskflow/commands.md`:

````markdown
# TaskFlow CLI Command Reference

## Global Flags

| Flag | Description |
|---|---|
| `--json` | Output JSON (recommended for Agent) |
| `--quiet` | Output only IDs |
| `--db <path>` | Override database path |

## Project Commands

### `taskflow project list [--status active|archived] --json`

```json
[
  {
    "id": "uuid",
    "name": "Sprint 1",
    "description": "First sprint",
    "status": "active",
    "created_at": "2026-03-29T10:00:00Z",
    "updated_at": "2026-03-29T10:00:00Z"
  }
]
```

### `taskflow project create --name "Name" [--desc "Desc"] --json`

Returns the created project object.

### `taskflow project show <id|name> --json`

Returns a single project object.

### `taskflow project update <id> [--name X] [--desc X] [--status archived] --json`

Returns the updated project object.

### `taskflow project delete <id>`

Returns: `Project <id> deleted`

## Issue Commands

### `taskflow issue list [filters...] --json`

Filters: `--project`, `--status`, `--assignee`, `--priority`, `--label`

```json
[
  {
    "id": "uuid",
    "seq_num": 1,
    "project_id": "uuid",
    "title": "Fix login",
    "status": "todo",
    "priority": 2,
    "assignee": "alice",
    "created_at": "2026-03-29T10:00:00Z",
    "updated_at": "2026-03-29T10:00:00Z"
  }
]
```

### `taskflow issue create --project <id|name> --title "Title" [options] --json`

Options: `--desc`, `--priority` (urgent/high/normal/low), `--assignee`, `--parent` (TF-N), `--due` (YYYY-MM-DD), `--estimate` (hours)

### `taskflow issue show <TF-N|uuid> --json`

Returns full issue object.

### `taskflow issue update <TF-N> [--title X] [--desc X] [--priority X] [--assignee X] [--due X] [--estimate N] --json`

Returns updated issue. Does NOT change status — use `move` for that.

### `taskflow issue move <TF-N> --status <target> --json`

State machine enforced. Valid transitions:
- `backlog → todo → in_progress → done`
- Any → `canceled`
- `done → todo` (reopen)
- `canceled → backlog` (restore)
- `in_progress → todo` (return)

Error on invalid transition:
```json
{"error": "invalid transition: backlog -> done (valid targets: [todo canceled])"}
```

### `taskflow issue delete <TF-N>`

Returns: `Issue TF-N deleted`

## Comment Commands

### `taskflow comment add --issue <TF-N> --body "text" [--author me] --json`

### `taskflow comment list --issue <TF-N> --json`

## Label Commands

### `taskflow label create --name "bug" [--color "#ff0000"] --json`

### `taskflow label list --json`

### `taskflow label add --issue <TF-N> --name "bug"`

### `taskflow label remove --issue <TF-N> --name "bug"`

## Relation Commands

### `taskflow relation add --source <TF-N> --target <TF-N> --type <blocks|related|duplicate> --json`

### `taskflow relation list --issue <TF-N> --json`

### `taskflow relation remove <relation-id>`
````

- [ ] **Step 3: Create workflows.md**

Create `.claude/skills/taskflow/workflows.md`:

````markdown
# TaskFlow Common Workflows

## Sprint Planning

```bash
# 1. 创建项目
taskflow project create --name "Sprint 2026-W14" --desc "Week 14 sprint" --json

# 2. 批量创建 Issue
taskflow issue create --project "Sprint 2026-W14" --title "Design auth flow" --priority high --assignee alice --json
taskflow issue create --project "Sprint 2026-W14" --title "Implement login API" --priority high --assignee bob --json
taskflow issue create --project "Sprint 2026-W14" --title "Write unit tests" --priority normal --assignee alice --json

# 3. 拆子任务
taskflow issue create --project "Sprint 2026-W14" --title "Design DB schema" --parent TF-1 --assignee alice --json
taskflow issue create --project "Sprint 2026-W14" --title "Create wireframes" --parent TF-1 --assignee alice --json

# 4. 添加关联
taskflow relation add --source TF-2 --target TF-1 --type blocks --json
```

## Bug Fix Flow

```bash
# 1. 创建 Bug Issue
taskflow issue create --project "Sprint 2026-W14" --title "Login 500 error on expired token" --priority urgent --json
taskflow label create --name "bug" --color "#ff0000" --json
taskflow label add --issue TF-6 --name "bug"

# 2. 开始修复
taskflow issue move TF-6 --status todo --json
taskflow issue move TF-6 --status in_progress --json
taskflow comment add --issue TF-6 --body "Root cause: token validation skipped for refresh endpoint" --json

# 3. 修复完成
taskflow issue move TF-6 --status done --json
taskflow comment add --issue TF-6 --body "Fixed in commit abc123" --json
```

## Feature Development (Epic Pattern)

```bash
# 1. 创建 Epic（父 Issue）
taskflow issue create --project MyProject --title "User Authentication System" --priority high --json

# 2. 拆分子任务
taskflow issue create --project MyProject --title "JWT token generation" --parent TF-1 --estimate 4 --json
taskflow issue create --project MyProject --title "Login endpoint" --parent TF-1 --estimate 3 --json
taskflow issue create --project MyProject --title "Logout endpoint" --parent TF-1 --estimate 2 --json
taskflow issue create --project MyProject --title "Auth middleware" --parent TF-1 --estimate 4 --json

# 3. 逐步推进
taskflow issue move TF-2 --status todo --json
taskflow issue move TF-2 --status in_progress --json
# ... work ...
taskflow issue move TF-2 --status done --json
```

## Progress Report (Agent Daily)

```bash
# 查询各状态统计
taskflow issue list --project "Sprint 2026-W14" --status backlog --json | jq length
taskflow issue list --project "Sprint 2026-W14" --status todo --json | jq length
taskflow issue list --project "Sprint 2026-W14" --status in_progress --json | jq length
taskflow issue list --project "Sprint 2026-W14" --status done --json | jq length

# 查看进行中任务
taskflow issue list --project "Sprint 2026-W14" --status in_progress --json

# 查看高优先级未完成
taskflow issue list --project "Sprint 2026-W14" --priority urgent --json
taskflow issue list --project "Sprint 2026-W14" --priority high --json
```

## Reopen / Restore

```bash
# 重开已完成的 Issue
taskflow issue move TF-5 --status todo --json
taskflow comment add --issue TF-5 --body "Reopened: regression found in v2.1" --json

# 恢复已取消的 Issue
taskflow issue move TF-8 --status backlog --json
taskflow comment add --issue TF-8 --body "Restored: requirements clarified" --json
```
````

- [ ] **Step 4: Commit**

```bash
git add .claude/skills/taskflow/
git commit -m "docs: add taskflow-skill Agent operation guide"
```

---

### Task 17: Final Verification

- [ ] **Step 1: Run full test suite**

```bash
cd /Users/alfredchaos/home/infinityflow/TaskFlow
go test -v -race ./...
```

Expected: All PASS

- [ ] **Step 2: Build final binary**

```bash
make build
```

Expected: `bin/taskflow` binary created

- [ ] **Step 3: End-to-end CLI verification**

```bash
# 清理测试数据
rm -f ~/.taskflow/taskflow.db

# 完整流程
./bin/taskflow project create --name "FinalTest" --json
./bin/taskflow issue create --project FinalTest --title "Task 1" --priority high --assignee me --json
./bin/taskflow issue create --project FinalTest --title "Task 2" --json
./bin/taskflow issue create --project FinalTest --title "Sub 1" --parent TF-1 --json
./bin/taskflow issue move TF-1 --status todo --json
./bin/taskflow issue move TF-1 --status in_progress --json
./bin/taskflow comment add --issue TF-1 --body "Working on it" --json
./bin/taskflow label create --name "feature" --color "#3B82F6" --json
./bin/taskflow label add --issue TF-1 --name "feature"
./bin/taskflow relation add --source TF-2 --target TF-1 --type blocks --json
./bin/taskflow issue show TF-1
./bin/taskflow issue list --project FinalTest
./bin/taskflow project list
```

Expected: All commands succeed, output correct

- [ ] **Step 4: Verify TUI launches**

```bash
./bin/taskflow
```

Expected: TUI launches showing Projects view with "FinalTest" project

- [ ] **Step 5: Final commit**

```bash
git add -A
git commit -m "chore: final verification pass"
```
