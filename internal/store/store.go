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
