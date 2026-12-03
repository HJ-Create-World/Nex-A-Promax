// Package store 管理 Nex-A-Promax 的 5 个本地 SQLite 库：
// v1 usage / v2 task / v3 history / v4 catalog / v5 migrations 元数据。
// 设计照抄原版 Nex-A 验证过的做法（见 docs/adr/0003）。
package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"     // 纯 Go SQLite，免 CGO
	_ "modernc.org/sqlite/vec"  // vec0 虚拟表（kb 向量检索，catalog v3）
)

// DBNames 按 v1-v5 命名的库
var DBNames = []string{"usage", "task", "history", "catalog"}

// Store 持有 5 个库的连接与迁移器
type Store struct {
	dir string
	// Usage / Task / History / Catalog 四库；migrations 元数据放每库的 schema_migrations 表
	Usage   *sql.DB
	Task    *sql.DB
	History *sql.DB
	Catalog *sql.DB
}

// Open 打开（必要时创建）数据目录下的全部库并跑迁移
func Open(dataDir string) (*Store, error) {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}
	s := &Store{dir: dataDir}
	open := func(name string) (*sql.DB, error) {
		dsn := "file:" + filepath.Join(dataDir, name+".sqlite") + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)"
		db, err := sql.Open("sqlite", dsn)
		if err != nil {
			return nil, err
		}
		// modernc/sqlite 是文件锁模型，单连接写足够 M0 规模
		db.SetMaxOpenConns(1)
		return db, nil
	}
	var err error
	if s.Usage, err = open("v1_usage"); err != nil {
		return nil, err
	}
	if s.Task, err = open("v2_task"); err != nil {
		return nil, err
	}
	if s.History, err = open("v3_history"); err != nil {
		return nil, err
	}
	if s.Catalog, err = open("v4_catalog"); err != nil {
		return nil, err
	}
	if err := s.migrateAll(); err != nil {
		return nil, err
	}
	return s, nil
}

// Close 关闭全部连接
func (s *Store) Close() error {
	var firstErr error
	for _, db := range []*sql.DB{s.Usage, s.Task, s.History, s.Catalog} {
		if db == nil {
			continue
		}
		if err := db.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// migration runner：每库一张 schema_migrations 表，按版本号顺序执行
func (s *Store) migrateAll() error {
	plan := map[*sql.DB][]migration{
		s.Usage:   usageMigrations,
		s.Task:    taskMigrations,
		s.History: historyMigrations,
		s.Catalog: catalogMigrations,
	}
	for db, ms := range plan {
		if err := migrate(db, ms); err != nil {
			return err
		}
	}
	return nil
}

type migration struct {
	version int
	name    string
	stmts   []string
}

func migrate(db *sql.DB, ms []migration) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY,
		name TEXT NOT NULL,
		applied_at TEXT NOT NULL DEFAULT (datetime('now'))
	)`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}
	var current int
	if err := db.QueryRow("SELECT COALESCE(MAX(version),0) FROM schema_migrations").Scan(&current); err != nil {
		return err
	}
	for _, m := range ms {
		if m.version <= current {
			continue
		}
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		for _, stmt := range m.stmts {
			if _, err := tx.Exec(stmt); err != nil {
				tx.Rollback()
				return fmt.Errorf("migration %d %s: %w", m.version, m.name, err)
			}
		}
		if _, err := tx.Exec("INSERT INTO schema_migrations(version,name) VALUES(?,?)", m.version, m.name); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}
