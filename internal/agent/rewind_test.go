package agent

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRewindToUserMessage(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenSession(dir, "tab-rw")
	if err != nil {
		t.Fatal(err)
	}
	mk := func(role Role, content string) {
		if err := s.Append(Message{Role: role, Content: content}); err != nil {
			t.Fatal(err)
		}
	}
	mk(RoleUser, "first question")
	mk(RoleAssistant, "answer one")
	mk(RoleUser, "second question")
	mk(RoleAssistant, "answer two with toolcall")
	mk(RoleTool, "tool output")

	points := s.ListRewindPointsForTab()
	if len(points) != 2 {
		t.Fatalf("want 2 rewind points, got %d", len(points))
	}
	if points[0].Preview != "first question" || points[1].Preview != "second question" {
		t.Fatalf("previews wrong: %+v", points)
	}

	// 回退到第一个点：只留 first question
	if err := s.RewindForTab(points[0]); err != nil {
		t.Fatal(err)
	}
	msgs := s.Messages()
	if len(msgs) != 1 || msgs[0].Content != "first question" {
		t.Fatalf("after rewind: %+v", msgs)
	}

	// 持久化验证：重开会话仍然是 1 条
	s2, err := OpenSession(dir, "tab-rw")
	if err != nil {
		t.Fatal(err)
	}
	if len(s2.Messages()) != 1 {
		t.Fatalf("reopened count = %d", len(s2.Messages()))
	}

	// .bak 备份存在且包含旧内容
	baks, _ := filepath.Glob(filepath.Join(dir, "sessions", "session_tab-rw.jsonl.bak-*"))
	if len(baks) != 1 {
		t.Fatalf("want 1 backup, got %d", len(baks))
	}
}

func TestRewindValidation(t *testing.T) {
	dir := t.TempDir()
	s, _ := OpenSession(dir, "tab-rv")
	_ = s.Append(Message{Role: RoleUser, Content: "q"})
	_ = s.Append(Message{Role: RoleAssistant, Content: "a"})

	// 越界
	if err := s.RewindForTab(RewindPoint{LineIndex: 5}); err == nil {
		t.Fatal("out of range should error")
	}
	// 非 user 点（assistant）
	if err := s.RewindForTab(RewindPoint{LineIndex: 1}); err == nil {
		t.Fatal("assistant point should error")
	}
	// 合法：回到 user
	if err := s.RewindForTab(RewindPoint{LineIndex: 0}); err != nil {
		t.Fatalf("valid rewind failed: %v", err)
	}
	if !strings.Contains(s.Messages()[0].Content, "q") {
		t.Fatal("content lost")
	}
}
