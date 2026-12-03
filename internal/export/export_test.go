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
