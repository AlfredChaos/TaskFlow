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

# 4. 添加依赖关联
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

# 查看进行中任务详情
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

## TUI Mode

```bash
# 启动交互式 TUI（无子命令时自动进入）
taskflow

# 快捷键：
# 1 - Projects 列表
# 2 - Board 看板（水平分栏 5 列）
# 3 - List 列表（按状态分组）
# 4 - Detail 详情
# ↑↓ - 导航
# ←→ - 看板切换列
# Enter - 打开详情
# s - 切换状态
# q/Esc - 退出/返回
```
