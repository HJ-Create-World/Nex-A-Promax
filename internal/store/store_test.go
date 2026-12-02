package store

import (
	"path/filepath"
	"testing"
)

func TestOpenCreatesDBsAndMigrations(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, db := range []*struct{ name string; db interface{} }{
		{"usage", s.Usage}, {"task", s.Task}, {"history", s.History}, {"catalog", s.Catalog},
	} {
		if db.db == nil {
			t.Fatalf("%s db is nil", db.name)
		}
	}
	var v int
	if err := s.Task.QueryRow("SELECT COALESCE(MAX(version),0) FROM schema_migrations").Scan(&v); err != nil || v < 1 {
		t.Fatalf("task migrations not applied: v=%d err=%v", v, err)
	}
	// catalog 表存在性
	var n int
	if err := s.Catalog.QueryRow("SELECT COUNT(*) FROM catalog_sessions").Scan(&n); err != nil {
		t.Fatal("catalog_sessions missing:", err)
	}
}

func TestMigrationIdempotent(t *testing.T) {
	dir := t.TempDir()
	s1, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	s1.Close()
	// 重开不应重复执行迁移
	s2, err := Open(filepath.Join(dir))
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()
	var cnt int
	_ = s2.Catalog.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version=1").Scan(&cnt)
	if cnt != 1 {
		t.Fatalf("migration version=1 applied %d times", cnt)
	}
}
