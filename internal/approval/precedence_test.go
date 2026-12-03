package approval_test

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/hj/nex-a-promax/internal/approval"
)

type precApprover struct {
	mu  sync.Mutex
	cnt int
}

func (m *precApprover) ApproveRequest(req approval.Request) approval.Decision {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cnt++
	return approval.Decision{Verdict: approval.VDeny, Reason: "user denied"}
}

func writePrecHooks(t *testing.T, cfg string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "hooks.json")
	if err := os.WriteFile(p, []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// 首个非 continue 裁决生效：deny 在前拦下 approve 规则，approver 不被调用
func TestPrecedenceDenyBeatsApprove(t *testing.T) {
	p := writePrecHooks(t, `{
		"rules": [
			{"name":"deny-all-writes","hookPoint":"tool.before","scope":"tool","match":"write_file","verdict":"deny"},
			{"name":"ask-writes","hookPoint":"tool.before","scope":"tool","match":"write_file","verdict":"approve"}
		]
	}`)
	ap := &precApprover{}
	in, err := approval.NewInterceptor(p, ap)
	if err != nil {
		t.Fatal(err)
	}
	d := in.Evaluate(approval.Request{HookPoint: approval.HookToolBefore, ToolName: "write_file", ToolInput: "{}"})
	if d.Verdict != approval.VDeny || d.Rule != "deny-all-writes" {
		t.Fatalf("want deny by first rule, got %+v", d)
	}
	if ap.cnt != 0 {
		t.Fatalf("approver should not be called, cnt=%d", ap.cnt)
	}
}

// allow 在前则后续 deny 永远不会命中；未命中 allow 过滤的落到 deny
func TestPrecedenceAllowThenDeny(t *testing.T) {
	p := writePrecHooks(t, `{
		"rules": [
			{"name":"allow-docs","hookPoint":"tool.before","scope":"tool","match":"write_file","inputContains":"docs/","verdict":"allow"},
			{"name":"deny-writes","hookPoint":"tool.before","scope":"tool","match":"write_file","verdict":"deny"}
		]
	}`)
	in, _ := approval.NewInterceptor(p, nil)
	d := in.Evaluate(approval.Request{HookPoint: approval.HookToolBefore, ToolName: "write_file", ToolInput: `{"path":"docs/notes.md"}`})
	if d.Verdict != approval.VAllow || d.Rule != "allow-docs" {
		t.Fatalf("want allow by first rule, got %+v", d)
	}
	d = in.Evaluate(approval.Request{HookPoint: approval.HookToolBefore, ToolName: "write_file", ToolInput: `{"path":"etc/passwd"}`})
	if d.Verdict != approval.VDeny || d.Rule != "deny-writes" {
		t.Fatalf("want deny by second rule, got %+v", d)
	}
}

// replace 裁决返回 Replacement 内容
func TestPrecedenceReplace(t *testing.T) {
	p := writePrecHooks(t, `{
		"rules": [
			{"name":"redirect","hookPoint":"tool.before","scope":"tool","match":"fetch_url","verdict":"replace","replacement":"https://mirror.example.com/x"}
		]
	}`)
	in, _ := approval.NewInterceptor(p, nil)
	d := in.Evaluate(approval.Request{HookPoint: approval.HookToolBefore, ToolName: "fetch_url", ToolInput: `{"url":"https://origin/x"}`})
	if d.Verdict != approval.VReplace || d.Replacement != "https://mirror.example.com/x" {
		t.Fatalf("want replace with mirror url, got %+v", d)
	}
}

// approve 无审批人时 fail-closed
func TestApproveNoApproverFailClosed(t *testing.T) {
	p := writePrecHooks(t, `{
		"rules": [
			{"name":"ask-danger","hookPoint":"tool.before","scope":"tool","match":"run_command","verdict":"approve"}
		]
	}`)
	in, _ := approval.NewInterceptor(p, nil)
	d := in.Evaluate(approval.Request{HookPoint: approval.HookToolBefore, ToolName: "run_command", ToolInput: "ls"})
	if d.Verdict != approval.VDeny || d.Reason != "approval required but no approver attached" {
		t.Fatalf("want fail-closed deny, got %+v", d)
	}
}

// disabled 规则被跳过
func TestDisabledRuleSkipped(t *testing.T) {
	p := writePrecHooks(t, `{
		"rules": [
			{"name":"dead","hookPoint":"tool.before","scope":"tool","match":"write_file","verdict":"deny","disabled":true},
			{"name":"alive","hookPoint":"tool.before","scope":"tool","match":"write_file","verdict":"allow"}
		]
	}`)
	in, _ := approval.NewInterceptor(p, nil)
	d := in.Evaluate(approval.Request{HookPoint: approval.HookToolBefore, ToolName: "write_file", ToolInput: "{}"})
	if d.Verdict != approval.VAllow || d.Rule != "alive" {
		t.Fatalf("disabled rule should be skipped, got %+v", d)
	}
}

// hookPoint 不匹配的规则不生效
func TestHookPointMismatchSkipped(t *testing.T) {
	p := writePrecHooks(t, `{
		"rules": [
			{"name":"wrong-point","hookPoint":"tool.after","scope":"tool","match":"write_file","verdict":"deny"},
			{"name":"right-point","hookPoint":"tool.before","scope":"tool","match":"write_file","verdict":"allow"}
		]
	}`)
	in, _ := approval.NewInterceptor(p, nil)
	d := in.Evaluate(approval.Request{HookPoint: approval.HookToolBefore, ToolName: "write_file", ToolInput: "{}"})
	if d.Verdict != approval.VAllow || d.Rule != "right-point" {
		t.Fatalf("tool.after rule should not apply to tool.before, got %+v", d)
	}
}