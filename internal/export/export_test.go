package export

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hj/nex-a-promax/internal/agent"
)

func TestExportMarkdown(t *testing.T) {
	dataDir := t.TempDir()
	msgs := []agent.Message{
		{ID: "u1", Role: agent.RoleUser, Content: "帮我查天气", CreatedAt: time.Now()},
		{ID: "a1", Role: agent.RoleAssistant, Content: "今天晴，25 度。", Model: "e2e-mock", CreatedAt: time.Now(),
			ToolCalls: []agent.ToolCall{{ID: "t1", Name: "run_command", Input: `{"cmd":"weather"}`}},
			Tokens: agent.TokenUsage{Input: 100, Output: 50}},
	}
	p, err := Export(dataDir, "tab-x", msgs, "e2e-mock")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, want := range []string{"# Nex-A-Promax 会话导出 · tab-x", "### user", "帮我查天气", "### assistant (e2e-mock)", "今天晴", "tool: run_command", "tokens: in=100 out=50", "消息: user=1 assistant=1", "工具: run_command×1", "时间: "} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in export", want)
		}
	}
	if filepath.Dir(p) != filepath.Join(dataDir, "exports") {
		t.Errorf("unexpected dir %s", filepath.Dir(p))
	}
}


func TestExportEmptySession(t *testing.T) {
	dataDir := t.TempDir()
	p, err := Export(dataDir, "empty-tab", nil, "")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	if !strings.Contains(s, "轮次: 0") || !strings.Contains(s, "in=0 out=0") {
		t.Errorf("empty session stats wrong: %s", s)
	}
	if strings.Contains(s, "\n- 时间: ") {
		t.Errorf("zero-time range should be omitted: %s", s)
	}
	if !strings.Contains(p, "empty-tab-") {
		t.Errorf("filename should contain tab id: %s", p)
	}
}

func TestExportLongToolInputTruncated(t *testing.T) {
	dataDir := t.TempDir()
	long := strings.Repeat("x", 400)
	msgs := []agent.Message{
		{ID: "a", Role: agent.RoleAssistant, Content: "run", CreatedAt: time.Now(),
			ToolCalls: []agent.ToolCall{{ID: "t", Name: "shell", Input: long}}},
	}
	p, err := Export(dataDir, "tab", msgs, "")
	if err != nil {
		t.Fatal(err)
	}
	s, _ := os.ReadFile(p)
	str := string(s)
	if !strings.Contains(str, strings.Repeat("x", 300)+" …") {
		t.Errorf("input not truncated at 300: len=%d", len(str))
	}
	if strings.Contains(str, strings.Repeat("x", 301)) {
		t.Errorf("input leaked beyond 300 chars")
	}
}

func TestExportToolCountSortedDesc(t *testing.T) {
	dataDir := t.TempDir()
	mk := func(id, name string) agent.Message {
		return agent.Message{ID: id, Role: agent.RoleAssistant, Content: ".", CreatedAt: time.Now(),
			ToolCalls: []agent.ToolCall{{ID: id, Name: name, Input: "{}"}}}
	}
	msgs := []agent.Message{mk("1", "shell"), mk("2", "shell"), mk("3", "shell"), mk("4", "fetch"), mk("5", "fetch"), mk("6", "edit")}
	p, err := Export(dataDir, "tab", msgs, "")
	if err != nil {
		t.Fatal(err)
	}
	s, _ := os.ReadFile(p)
	str := string(s)
	iShell := strings.Index(str, "shell×3")
	iFetch := strings.Index(str, "fetch×2")
	iEdit := strings.Index(str, "edit×1")
	if iShell < 0 || iFetch < 0 || iEdit < 0 || !(iShell < iFetch && iFetch < iEdit) {
		t.Errorf("tool line not sorted desc: %s", str[strings.Index(str, "- 工具:"):][:60])
	}
}
