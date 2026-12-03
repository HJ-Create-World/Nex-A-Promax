package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMaybeCompactTriggers(t *testing.T) {
	oldT, oldK := CompactThreshold, CompactKeep
	CompactThreshold, CompactKeep = 10, 5
	defer func() { CompactThreshold, CompactKeep = oldT, oldK }()

	dataDir := t.TempDir()
	s, err := OpenSession(dataDir, "compact-test")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 12; i++ {
		if err := s.Append(Message{Role: RoleUser, Content: "msg-" + strings.Repeat("x", 3) + string(rune('A'+i))}); err != nil {
			t.Fatal(err)
		}
	}
	did, err := s.MaybeCompact()
	if err != nil {
		t.Fatal(err)
	}
	if !did {
		t.Fatal("expected compaction to trigger")
	}
	// 压缩后：1 摘要 + 5 保留
	if got := len(s.Messages()); got != 6 {
		t.Fatalf("after compact = %d messages, want 6", got)
	}
	if !strings.Contains(s.Messages()[0].Content, "compacted: 7 messages") {
		t.Fatalf("summary missing: %s", s.Messages()[0].Content)
	}
	// 备份文件存在
	matches, _ := filepath.Glob(filepath.Join(dataDir, "sessions", "session_compact-test.jsonl.compact-*"))
	if len(matches) != 1 {
		t.Fatalf("backup files = %v", matches)
	}

	// 重开回放：HMAC 行签名有效，消息一致
	s2, err := OpenSession(dataDir, "compact-test")
	if err != nil {
		t.Fatal(err)
	}
	if got := len(s2.Messages()); got != 6 {
		t.Fatalf("reopened = %d, want 6", got)
	}
	last := s2.Messages()[5].Content
	if !strings.HasPrefix(last, "msg-") {
		t.Fatalf("tail preserved: %q", last)
	}
}

func TestMaybeCompactBelowThreshold(t *testing.T) {
	dataDir := t.TempDir()
	s, err := OpenSession(dataDir, "compact-noop")
	if err != nil {
		t.Fatal(err)
	}
	_ = s.Append(Message{Role: RoleUser, Content: "only one"})
	did, err := s.MaybeCompact()
	if err != nil || did {
		t.Fatalf("did=%v err=%v, want false/nil", did, err)
	}
}

func TestCompactSummaryTruncation(t *testing.T) {
	old := []Message{
		{Role: RoleUser, Content: strings.Repeat("长", 100)},
		{Role: RoleAssistant, Content: "ok\nnewline", ToolCalls: []ToolCall{{Name: "run_command"}}},
	}
	sm := compactSummary(old)
	if !strings.Contains(sm, "compacted: 2 messages, 1 tool calls hidden") {
		t.Fatalf("header wrong: %s", sm)
	}
	// 长内容截断到 60 rune + 省略号
	if !strings.Contains(sm, "…") {
		t.Fatal("truncation marker missing")
	}
	// 换行折叠
	if strings.Contains(sm, "ok\nnewline") {
		t.Fatal("newline not folded")
	}
	_ = os.Getenv // keep os import used
	_ = filepath.Join
}