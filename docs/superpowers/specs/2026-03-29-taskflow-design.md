# TaskFlow 设计规范

> CLI 版 Linear 任务管理工具，Golang + Bubble Tea TUI，本地 SQLite 存储

## 1. 概述

TaskFlow 是一个终端原生的项目管理工具，复刻 Linear 的核心体验。支持 Projects → Issues → Sub-issues 三层任务结构，提供看板和列表双视图，通过 CLI 子命令支持 Agent 集成。

### 核心目标

- 终端内完成所有项目管理操作
- 零配置、单二进制、离线运行
- Agent 可通过 CLI 子命令完整操控

### 技术栈

| 组件 | 选型 |
|---|---|
| 语言 | Go 1.22+ |
| TUI | Bubble Tea + Lip Gloss + Bubbles |
| CLI | Cobra |
| 存储 | SQLite (modernc.org/sqlite，纯 Go 无 CGO) |
| 表格输出 | tablewriter |

## 2. 数据模型

### 2.1 三层结构

```
Project → Issue → SubIssue (parent_id 不为空的 Issue)
```

SubIssue 复用 Issue 表，通过 `parent_id` 字段区分层级。

### 2.2 Project 表

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | UUID |
| name | TEXT | NOT NULL UNIQUE | 项目名称 |
| description | TEXT | | 项目描述 |
| status | TEXT | NOT NULL DEFAULT 'active' | active / archived |
| created_at | DATETIME | NOT NULL | 创建时间 |
| updated_at | DATETIME | NOT NULL | 更新时间 |

### 2.3 Issue 表

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | UUID |
| seq_num | INTEGER | UNIQUE AUTO INCREMENT | 全局自增序号，对外显示 TF-{seq_num} |
| project_id | TEXT | FK → project.id, NOT NULL | 所属项目 |
| parent_id | TEXT | FK → issue.id, NULLABLE | 父 Issue，NULL 表示顶级 |
| title | TEXT | NOT NULL | 标题 |
| description | TEXT | | 描述（Markdown） |
| status | TEXT | NOT NULL DEFAULT 'backlog' | 见状态机 |
| priority | INTEGER | NOT NULL DEFAULT 3 | 0=None, 1=Urgent, 2=High, 3=Normal, 4=Low |
| assignee | TEXT | | 负责人 |
| due_date | DATE | NULLABLE | 截止日期 |
| estimate | INTEGER | NULLABLE | 预估工时（小时） |
| created_at | DATETIME | NOT NULL | 创建时间 |
| updated_at | DATETIME | NOT NULL | 更新时间 |

### 2.4 Label 表

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | UUID |
| name | TEXT | NOT NULL UNIQUE | 标签名 |
| color | TEXT | | 颜色（hex，用于 TUI） |

### 2.5 Issue_Label 关联表

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| issue_id | TEXT | FK → issue.id | |
| label_id | TEXT | FK → label.id | |
| PK | | (issue_id, label_id) | 联合主键 |

### 2.6 Comment 表

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | UUID |
| issue_id | TEXT | FK → issue.id, NOT NULL | 所属 Issue |
| body | TEXT | NOT NULL | 评论内容（Markdown） |
| author | TEXT | NOT NULL | 作者 |
| created_at | DATETIME | NOT NULL | 创建时间 |

### 2.7 Issue_Relation 表

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | UUID |
| source_id | TEXT | FK → issue.id, NOT NULL | 源 Issue |
| target_id | TEXT | FK → issue.id, NOT NULL | 目标 Issue |
| type | TEXT | NOT NULL | blocks / related / duplicate |
| | | UNIQUE(source_id, target_id, type) | 唯一约束 |

### 2.8 Assignee 约定

- `assignee` 字段存储自由文本（用户名/昵称）
- CLI 的 `--assignee me` 会读取环境变量 `TASKFLOW_USER`，未设置则使用系统用户名（`whoami`）
- `taskflow issue list --assignee me` 自动展开

### 2.9 存储配置

- 默认路径：`~/.taskflow/taskflow.db`
- 环境变量覆盖：`TASKFLOW_DB_PATH`
- 首次运行自动建表（migration）
- 使用 `database/sql` + `modernc.org/sqlite`

## 3. 状态机

### 3.1 状态值

`backlog` | `todo` | `in_progress` | `done` | `canceled`

### 3.2 合法流转

| 从 | 到 | 条件 |
|---|---|---|
| backlog | todo | |
| todo | in_progress | |
| in_progress | done | |
| done | todo | 重开 |
| canceled | backlog | 恢复 |
| backlog | canceled | |
| todo | canceled | |
| in_progress | canceled | |
| in_progress | todo | 退回 |

### 3.3 非法流转

- 不允许跳跃前进（如 backlog → done）
- canceled 只能恢复到 backlog

## 4. CLI 命令体系

### 4.1 两种模式

**交互 TUI 模式：**
```bash
taskflow                    # 启动 TUI 主界面
```

**单次命令模式（Agent 调用）：**
```bash
# Project 命令
taskflow project list [--status active]
taskflow project create --name "Sprint 1" [--desc "描述"]
taskflow project show <id|name>
taskflow project update <id> [--name X] [--desc X] [--status archived]
taskflow project delete <id>

# Issue 命令
taskflow issue list [--project <id>] [--status todo] [--assignee <name>] [--priority high] [--label bug] [--json]
taskflow issue create --project <id> --title "标题" [--desc "描述"] [--priority high] [--assignee me] [--due 2026-04-01] [--estimate 4] [--parent <id>]
taskflow issue show <id>
taskflow issue update <id> [--title X] [--desc X] [--status in_progress] [--priority X] [--assignee X] [--due X] [--estimate X]
taskflow issue delete <id>
taskflow issue move <id> --status todo          # 状态流转（带合法性校验）

# Comment 命令
taskflow comment add --issue <id> --body "内容" [--author me]
taskflow comment list --issue <id>

# Label 命令
taskflow label create --name "bug" [--color "#ff0000"]
taskflow label list
taskflow label add --issue <id> --name "bug"
taskflow label remove --issue <id> --name "bug"

# Relation 命令
taskflow relation add --source <id> --target <id> --type blocks
taskflow relation list --issue <id>
taskflow relation remove <id>
```

### 4.2 输出格式

- **默认**：终端表格（tablewriter）
- **`--json`**：JSON 输出，Agent 默认使用
- **`--quiet`**：仅输出 ID

### 4.3 Issue ID 格式

对外使用短 ID：`TF-{seq_num}`（如 `TF-42`）。内部存储 UUID，`seq_num` 全局自增。命令中 `<id>` 同时支持短 ID 和 UUID。

## 5. TUI 视图

### 5.1 主界面

```
┌─ TaskFlow ──────────────────────────────────────────┐
│ [1]Projects  [2]Board  [3]List  [4]Detail  [q]Quit  │
├──────────────────────────────────────────────────────┤
│                                                      │
│  （当前视图内容区）                                    │
│                                                      │
├──────────────────────────────────────────────────────┤
│ ↑↓ Navigate │ Enter:Open │ /:Search │ c:Create │ ?:Help│
└──────────────────────────────────────────────────────┘
```

### 5.2 视图说明

| 视图 | 快捷键 | 说明 |
|---|---|---|
| Projects | `1` | 项目列表，显示名称、Issue 统计、状态 |
| Board | `2` | 水平分栏看板，5 列按状态分组，左右切换列，上下滚动 Issue |
| List | `3` | 按状态分组的紧凑列表，支持排序筛选 |
| Detail | `4` | Issue 完整详情，含子 Issue、评论、关联 |

### 5.3 快捷键

| 键 | 功能 |
|---|---|
| `1-4` | 切换视图 |
| `↑/↓` | 上下导航 |
| `←/→` | 看板中切换列 |
| `Enter` | 打开详情 |
| `c` | 新建 Issue |
| `e` | 编辑 Issue |
| `s` | 切换状态 |
| `/` | 搜索 |
| `f` | 筛选 |
| `q/Esc` | 返回/退出 |

### 5.4 看板视图细节

水平分栏，每列代表一个状态：

```
┌─ backlog ──┐┌─── todo ───┐┌─ in_progress ┐┌─── done ───┐┌─ canceled ──┐
│ TF-1 标题1  ││ TF-3 标题3  ││ TF-5 标题5    ││ TF-7 标题7  ││ TF-8 标题8   │
│ TF-2 标题2  ││ TF-4 标题4  ││ TF-6 标题6    ││             ││              │
│             ││             ││               ││             ││              │
└─────────────┘└─────────────┘└───────────────┘└─────────────┘└──────────────┘
```

- 列宽自适应终端宽度，最小 20 字符
- Issue 卡片显示：短 ID + 标题 + 优先级标记 + 标签
- 左右键切换焦点列，上下键切换 Issue
- 按 `s` 弹出状态选择，仅显示合法目标状态

## 6. 项目结构

```
taskflow/
├── cmd/
│   └── taskflow/
│       └── main.go              # 入口
├── internal/
│   ├── model/
│   │   ├── project.go           # Project 数据结构
│   │   ├── issue.go             # Issue/SubIssue 数据结构
│   │   ├── comment.go           # Comment 数据结构
│   │   ├── label.go             # Label 数据结构
│   │   └── relation.go          # IssueRelation 数据结构
│   ├── store/
│   │   ├── store.go             # Store 接口 + SQLite 初始化 + migration
│   │   ├── project.go           # Project CRUD
│   │   ├── issue.go             # Issue CRUD（含子 Issue）
│   │   ├── comment.go           # Comment CRUD
│   │   ├── label.go             # Label CRUD + 关联
│   │   └── relation.go          # Relation CRUD
│   ├── tui/
│   │   ├── app.go               # Bubble Tea 主程序（路由/视图切换）
│   │   ├── projects.go          # Projects 视图
│   │   ├── board.go             # Board 看板视图
│   │   ├── list.go              # List 列表视图
│   │   ├── detail.go            # Issue 详情视图
│   │   ├── editor.go            # 创建/编辑表单
│   │   └── styles.go            # Lip Gloss 样式
│   └── cli/
│       ├── root.go              # Cobra 根命令
│       ├── project.go           # project 子命令
│       ├── issue.go             # issue 子命令
│       ├── comment.go           # comment 子命令
│       ├── label.go             # label 子命令
│       ├── relation.go          # relation 子命令
│       └── output.go            # JSON/Table 输出格式化
├── go.mod
├── go.sum
├── Makefile
└── docs/
    └── superpowers/
        └── specs/
            └── 2026-03-29-taskflow-design.md
```

## 7. taskflow-skill

### 7.1 目录结构

```
.claude/skills/taskflow/
├── skill.md              # 技能入口
├── commands.md           # 命令参考手册
└── workflows.md          # 常见工作流
```

### 7.2 skill.md 要点

- **触发条件**：用户提到任务管理、issue、project、看板、进度跟踪等
- **能力**：通过 `taskflow` CLI 命令完整管理项目和任务
- **约束**：
  - 所有命令默认加 `--json` 以便解析
  - 状态流转遵循状态机规则
  - 删除操作需用户确认
  - 创建 Issue 时必须指定 project

### 7.3 commands.md 要点

- 完整命令参数说明
- 每条命令附带 `--json` 输出示例
- 错误码和错误消息说明

### 7.4 workflows.md 要点

- **Sprint 规划**：建项目 → 批量创建 Issue → 拆子 Issue → 跟踪
- **Bug 修复**：创建 Issue（label: bug）→ in_progress → 关联 PR → done
- **功能开发**：创建 Epic（父 Issue）→ 拆子任务 → 逐步完成
- **Agent 日报**：查询各状态 Issue 数量 → 生成进度报告

## 8. 核心依赖

| 包 | 版本 | 用途 |
|---|---|---|
| github.com/charmbracelet/bubbletea | latest | TUI 框架 |
| github.com/charmbracelet/lipgloss | latest | 样式渲染 |
| github.com/charmbracelet/bubbles | latest | 预置组件 |
| github.com/spf13/cobra | latest | CLI 命令框架 |
| modernc.org/sqlite | latest | 纯 Go SQLite |
| github.com/olekukonez/tablewriter | latest | 终端表格 |
| github.com/google/uuid | latest | UUID 生成 |

## 9. 非功能性要求

- 单二进制发布，无外部依赖
- 跨平台：macOS / Linux（Windows 可选）
- 终端最小宽度支持 80 列
- 数据库文件权限 0600
- 命令响应时间 < 100ms（本地 SQLite）
