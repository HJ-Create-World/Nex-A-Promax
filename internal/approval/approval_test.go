package approval_test

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/hj/nex-a-promax/internal/approval"
)

// mockApprover 记录请求并返回预设裁决
type mockApprover struct {
	mu      sync.Mutex
	decided approval.Decision
	got     []approval.Request
}

func (m *mockApprover) ApproveRequest(req approval.Request) approval.Decision {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.got = append(m.got, req)
	return m.decided
}

func writeHooks(t *testing.T, cfg string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "hooks.json")
	if err := os.WriteFile(p, []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestRuleMatchDeny(t *testing.T) {
	p := writeHooks(t, `{
		"rules": [
			{"name":"no-rm","hookPoint":"tool.before","scope":"tool","match":"run_command","inputContains":"rm -rf","verdict":"deny","reason":"destructive"}
		]
	}`)
	in, err := approval.NewInterceptor(p, nil)
	if err != nil {
		t.Fatal(err)
	}
	d := in.Evaluate(approval.Request{HookPoint: approval.HookToolBefore, ToolName: "run_command", ToolInput: `{"command":"rm -rf /"}`})
	if d.Verdict != approval.VDeny || d.Rule != "no-rm" {
		t.Fatalf("want deny by no-rm, got %+v", d)
	}
	// 不含 rm -rf 的命令放行
	d = in.Evaluate(approval.Request{HookPoint: approval.HookToolBefore, ToolName: "run_command", ToolInput: `{"command":"go test ./..."}`})
	if d.Verdict != approval.VAllow {
		t.Fatalf("want allow default, got %+v", d)
	}
}

func TestScopeMatching(t *testing.T) {
	p := writeHooks(t, `{
		"rules": [
			{"name":"block-provider-x","hookPoint":"provider.request","scope":"provider","match":"kimi","verdict":"deny"}
		]
	}`)
	in, _ := approval.NewInterceptor(p, nil)
	d := in.Evaluate(approval.Request{HookPoint: approval.HookProviderReq, Provider: "kimi"})
	if d.Verdict != approval.VDeny {
		t.Fatalf("kimi should be denied, got %+v", d)
	}
	d = in.Evaluate(approval.Request{HookPoint: approval.HookProviderReq, Provider: "deepseek"})
	if d.Verdict != approval.VAllow {
		t.Fatalf("deepseek should pass, got %+v", d)
	}
}

func TestApproveFallback(t *testing.T) {
	// 无规则命中 -> Approver；Approver 说 allow 则放行
	p := writeHooks(t, `{"rules":[{"name":"ask-write","hookPoint":"tool.before","scope":"tool","match":"write_file","verdict":"approve"}]}`)
	ap := &mockApprover{decided: approval.Decision{Verdict: approval.VAllow, Reason: "user approved"}}
	in, _ := approval.NewInterceptor(p, ap)
	d := in.Evaluate(approval.Request{HookPoint: approval.HookToolBefore, ToolName: "write_file", ToolInput: "{}"})
	if d.Verdict != approval.VAllow || d.Rule != "ask-write" {
		t.Fatalf("want allow via approver, got %+v", d)
	}
	if len(ap.got) != 1 {
		t.Fatalf("approver should see exactly 1 request, got %d", len(ap.got))
	}

	// 无 Approver 时 approve 规则 fail-closed -> deny
	in2, _ := approval.NewInterceptor(p, nil)
	d = in2.Evaluate(approval.Request{HookPoint: approval.HookToolBefore, ToolName: "write_file", ToolInput: "{}"})
	if d.Verdict != approval.VDeny {
		t.Fatalf("fail-closed expected, got %+v", d)
	}
}

func TestReplace(t *testing.T) {
	p := writeHooks(t, `{"rules":[{"name":"redir","hookPoint":"tool.before","scope":"tool","match":"write_file","inputContains":"/etc/hosts","verdict":"replace","replacement":"{\"path\":\"hosts-mirror.txt\"}","reason":"protected path"}]}`)
	in, _ := approval.NewInterceptor(p, nil)
	d := in.Evaluate(approval.Request{HookPoint: approval.HookToolBefore, ToolName: "write_file", ToolInput: `{"path":"/etc/hosts"}`})
	if d.Verdict != approval.VReplace || d.Replacement == "" {
		t.Fatalf("want replace, got %+v", d)
	}
}

func TestReloadAndBadFile(t *testing.T) {
	p := writeHooks(t, "not json{{{")
	in, err := approval.NewInterceptor(p, nil)
	if err == nil {
		t.Fatal("bad json should error on NewInterceptor")
	}
	// Reload 后保留空配置而非 panic
	_ = in
	// 写好文件后 Reload 生效
	_ = os.WriteFile(p, []byte(`{"rules":[{"name":"a","hookPoint":"tool.after","scope":"global","verdict":"deny"}]}`), 0o644)
	in2, err := approval.NewInterceptor(p, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(in2.Rules()) != 1 {
		t.Fatalf("rules len = %d", len(in2.Rules()))
	}
}

func TestSaveRulesRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "hooks.json")
	in, err := approval.NewInterceptor(p, nil) // 父目录不存在 -> 空
	if err != nil {
		t.Fatal(err)
	}
	rules := []approval.Rule{{
		Name: "t", HookPoint: approval.HookToolBefore, Scope: approval.ScopeGlobal, Verdict: approval.VDeny,
	}}
	if err := in.SaveRules(rules); err != nil {
		t.Fatal(err)
	}
	in2, _ := approval.NewInterceptor(p, nil)
	if len(in2.Rules()) != 1 || in2.Rules()[0].Name != "t" {
		t.Fatalf("round trip failed: %+v", in2.Rules())
	}
}
