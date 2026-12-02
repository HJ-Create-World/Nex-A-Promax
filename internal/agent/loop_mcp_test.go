package agent

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hj/nex-a-promax/internal/mcpclient"
	"github.com/hj/nex-a-promax/internal/provider"
)

type fakeExec struct{}

func (fakeExec) Definitions() []provider.ToolDef {
	return []provider.ToolDef{{Name: "run_command"}}
}
func (fakeExec) Execute(ctx context.Context, name, input string) (string, error) {
	return "builtin:" + name, nil
}

func buildMCPHelper(t *testing.T) string {
	t.Helper()
	exe := filepath.Join(t.TempDir(), "mcp-test-server.exe")
	cmd := exec.Command("go", "build", "-o", exe, "github.com/hj/nex-a-promax/cmd/mcp-test-server")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build helper: %v\n%s", err, out)
	}
	return exe
}

func TestLoopMCPToolRouting(t *testing.T) {
	exe := buildMCPHelper(t)
	mgr := mcpclient.NewManager()
	if _, err := mgr.Start(context.Background(), mcpclient.Config{Name: "t1", Command: exe}); err != nil {
		t.Fatalf("mcp start: %v", err)
	}
	defer mgr.StopAll()

	l := &Loop{tools: fakeExec{}, MCP: mgr}

	// mergedToolDefs：内置 1 个 + mcp 2 个
	defs := l.mergedToolDefs()
	if len(defs) != 3 {
		t.Fatalf("want 3 defs, got %d", len(defs))
	}

	// mcp_ 前缀路由到 MCP 服务器
	mcpCall := provider.WireToolCall{}
	mcpCall.Function.Name = "mcp_t1_echo"
	mcpCall.Function.Arguments = `{"text":"routed"}`
	out, err := l.executeWithApproval(context.Background(), "tab1", mcpCall)
	if err != nil {
		t.Fatalf("mcp route: %v", err)
	}
	if !strings.Contains(out, "echo: routed") {
		t.Fatalf("mcp output wrong: %q", out)
	}

	// 非前缀走内置
	bCall := provider.WireToolCall{}
	bCall.Function.Name = "run_command"
	bCall.Function.Arguments = "{}"
	out2, err := l.executeWithApproval(context.Background(), "tab1", bCall)
	if err != nil || out2 != "builtin:run_command" {
		t.Fatalf("builtin route: %v %q", err, out2)
	}

	// 未连接的 server
	gCall := provider.WireToolCall{}
	gCall.Function.Name = "mcp_ghost_tool"
	gCall.Function.Arguments = "{}"
	_, ghostErr := l.executeWithApproval(context.Background(), "tab1", gCall)
	if ghostErr == nil || !strings.Contains(ghostErr.Error(), "not connected") {
		t.Fatalf("ghost server must error: %v", ghostErr)
	}
	// 该调用返回 error（server not connected），验证错误信息从 executeWithApproval 透传
}

func TestSplitMCPName(t *testing.T) {
	if s, tl, ok := splitMCPName("mcp_fs_read_file"); !ok || s != "fs" || tl != "read_file" {
		t.Fatalf("split: %v %v %v", s, tl, ok)
	}
	if _, _, ok := splitMCPName("run_command"); ok {
		t.Fatal("non-mcp must not split")
	}
	if _, _, ok := splitMCPName("mcp_nounderscore"); ok {
		t.Fatal("missing tool part must fail")
	}
}
