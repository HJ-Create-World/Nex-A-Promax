package mcpclient

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// buildHelper 编译测试服务器到临时目录
func buildHelper(t *testing.T) string {
	t.Helper()
	exe := filepath.Join(t.TempDir(), "mcp-test-server.exe")
	cmd := exec.Command("go", "build", "-o", exe, "github.com/hj/nex-a-promax/cmd/mcp-test-server")
	cmd.Env = append(cmd.Environ(), "GOCACHE="+t.TempDir())
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build helper: %v\n%s", err, out)
	}
	return exe
}

func TestManagerStartAndCallTool(t *testing.T) {
	exe := buildHelper(t)
	m := NewManager()
	ctx := context.Background()
	s, err := m.Start(ctx, Config{Name: "test", Command: exe})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer m.StopAll()

	tools := s.Tools()
	if len(tools) != 2 {
		t.Fatalf("want 2 tools, got %d: %+v", len(tools), tools)
	}
	if tools[0].Name != "mcp_test_echo" {
		t.Fatalf("tool name prefix wrong: %s", tools[0].Name)
	}

	out, err := s.CallTool(ctx, "echo", map[string]any{"text": "hello"})
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if !strings.Contains(out, "echo: hello") {
		t.Fatalf("unexpected output: %q", out)
	}

	// isError 结果 → [error] 前缀
	out2, err := s.CallTool(ctx, "fail", map[string]any{})
	if err != nil {
		t.Fatalf("CallTool fail: %v", err)
	}
	if !strings.HasPrefix(out2, "[error]") {
		t.Fatalf("expected [error] prefix, got %q", out2)
	}

	// Manager.GetServer / ListServers
	if _, ok := m.GetServer("test"); !ok {
		t.Fatal("GetServer test missing")
	}
	names := m.ListServers()
	if len(names) != 1 || names[0] != "test" {
		t.Fatalf("ListServers: %v", names)
	}
}

func TestStartBadCommand(t *testing.T) {
	m := NewManager()
	_, err := m.Start(context.Background(), Config{Name: "bad", Command: "definitely-not-exist-xyz"})
	if err == nil {
		t.Fatal("bad command must fail")
	}
}

func TestStartTimeout(t *testing.T) {
	m := NewManager()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	// 用一个不存在的命令让握手在超时内失败
	_, err := m.Start(ctx, Config{Name: "slow", Command: "definitely-not-exist-xyz"})
	if err == nil {
		t.Fatal("timeout must produce error")
	}
}
