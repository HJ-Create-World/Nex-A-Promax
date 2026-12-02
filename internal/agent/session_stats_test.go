package agent

import (
	"testing"
)

func TestSessionContextStats(t *testing.T) {
	s, err := OpenSession(t.TempDir(), "stats-tab")
	if err != nil {
		t.Fatal(err)
	}
	c, tok, n, tc := s.ContextStats()
	if c != 0 || tok != 0 || n != 0 || tc != 0 {
		t.Fatalf("empty session stats = %d %d %d %d", c, tok, n, tc)
	}
	if err := s.Append(Message{Role: RoleUser, Content: "hello world"}); err != nil { // 11 runes
		t.Fatal(err)
	}
	if err := s.Append(Message{Role: RoleAssistant, Content: "你好，世界。", ToolCalls: []ToolCall{{Name: "run_command"}, {Name: "read_file"}}}); err != nil {
		t.Fatal(err)
	}
	c, tok, n, tc = s.ContextStats()
	if n != 2 {
		t.Fatalf("msgs = %d", n)
	}
	if c != 11+6 { // "hello world"=11, "你好，世界。"=6 runes
		t.Fatalf("chars = %d", c)
	}
	if tok != c/4 {
		t.Fatalf("approxTokens = %d", tok)
	}
	if tc != 2 {
		t.Fatalf("toolCalls = %d", tc)
	}
}