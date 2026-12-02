package agent

import (
	"path/filepath"
	"testing"
)

func TestTabManagerCRUD(t *testing.T) {
	dir := t.TempDir()
	m, err := NewManager(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.ListTabsForTab()) != 0 {
		t.Fatal("expected empty tabs on fresh start")
	}
	t1, err := m.CreateTabForTab("Test 1")
	if err != nil {
		t.Fatal(err)
	}
	t2, _ := m.CreateTabForTab("Test 2")
	tabs := m.ListTabsForTab()
	for _, tb := range tabs {
		want := tb.ID == t2.ID
		if tb.Active != want {
			t.Fatalf("active state wrong for %s: got %v want %v", tb.ID, tb.Active, want)
		}
	}
	if err := m.RenameTabForTab(t1.ID, "Renamed"); err != nil {
		t.Fatal(err)
	}
	if err := m.ActivateTabForTab(t1.ID); err != nil {
		t.Fatal(err)
	}
	active, ok := m.ActiveTabForTab()
	if !ok || active.ID != t1.ID {
		t.Fatal("activate failed")
	}
	if err := m.CloseTabWithPolicy(t1.ID); err != nil {
		t.Fatal(err)
	}
	if len(m.ListTabsForTab()) != 1 {
		t.Fatal("close failed")
	}
	if err := m.CloseTabWithPolicy("nonexistent"); err == nil {
		t.Fatal("expected error closing nonexistent tab")
	}
}

func TestTabLayoutPersistence(t *testing.T) {
	dir := t.TempDir()
	m, _ := NewManager(dir)
	t1, _ := m.CreateTabForTab("Persist me")
	m.RenameTabForTab(t1.ID, "Persisted")
	// 重启：新 Manager 应恢复布局
	m2, err := NewManager(dir)
	if err != nil {
		t.Fatal(err)
	}
	tabs := m2.ListTabsForTab()
	if len(tabs) != 1 || tabs[0].Title != "Persisted" {
		t.Fatalf("layout not restored: %+v", tabs)
	}
	_ = filepath.Join
}

func TestSessionReplay(t *testing.T) {
	dir := t.TempDir()
	s1, err := OpenSession(dir, "tabA")
	if err != nil {
		t.Fatal(err)
	}
	if err := s1.Append(Message{Role: RoleUser, Content: "hello"}); err != nil {
		t.Fatal(err)
	}
	if err := s1.Append(Message{Role: RoleAssistant, Content: "hi", Model: "deepseek-chat"}); err != nil {
		t.Fatal(err)
	}
	// 重开：回放两条
	s2, err := OpenSession(dir, "tabA")
	if err != nil {
		t.Fatal(err)
	}
	msgs := s2.Messages()
	if len(msgs) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(msgs))
	}
	if msgs[0].Content != "hello" || msgs[1].Content != "hi" {
		t.Fatalf("replay content mismatch: %+v", msgs)
	}
	// LastN
	if len(s2.LastN(1)) != 1 || s2.LastN(1)[0].Content != "hi" {
		t.Fatal("LastN failed")
	}
	if s2.FilePath() == "" {
		t.Fatal("FilePath empty")
	}
}
