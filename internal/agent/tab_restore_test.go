package agent

import (
	"strings"
	"testing"
)

func TestRestoreArchivedTab(t *testing.T) {
	dir := t.TempDir()
	m, err := NewManager(dir)
	if err != nil {
		t.Fatal(err)
	}
	t1, err := m.CreateTabForTab("")
	if err != nil {
		t.Fatal(err)
	}
	m.RenameTabForTab(t1.ID, "restore me")
	// 写一条会话消息再关闭
	sess, err := m.GetSessionForTab(t1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := sess.Append(Message{Role: RoleUser, Content: "hello archived"}); err != nil {
		t.Fatal(err)
	}
	if err := m.CloseTabWithPolicy(t1.ID); err != nil {
		t.Fatal(err)
	}
	if len(m.ListTabsForTab()) != 0 {
		t.Fatal("tab should be closed")
	}
	// 恢复
	t2, err := m.RestoreArchivedTabForTab(t1.ID, "restore me")
	if err != nil {
		t.Fatal(err)
	}
	if t2.ID != t1.ID || t2.Title != "restore me" || !t2.Active {
		t.Fatalf("restored = %+v", t2)
	}
	// 会话历史回放
	sess2, err := m.GetSessionForTab(t2.ID)
	if err != nil {
		t.Fatal(err)
	}
	msgs := sess2.Messages()
	if len(msgs) != 1 || msgs[0].Role != RoleUser || !strings.Contains(msgs[0].Content, "hello archived") {
		t.Fatalf("messages = %+v", msgs)
	}
	// 重复恢复幂等
	t3, err := m.RestoreArchivedTabForTab(t1.ID, "restore me")
	if err != nil || t3.ID != t1.ID {
		t.Fatalf("idempotent restore = %+v err=%v", t3, err)
	}
}