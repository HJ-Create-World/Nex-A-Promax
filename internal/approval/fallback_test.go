package approval

import (
	"path/filepath"
	"testing"
)

// 回归：无匹配规则时即使挂着 UIApprover 也直接放行
// （修复前：approver != nil 兜底把每次请求都送交互审批，云宿主/飞书 Bot 无前端场景永久阻塞）
func TestNoRuleFallbackAllowsWithoutBlocking(t *testing.T) {
	dir := t.TempDir()
	in, err := NewInterceptor(filepath.Join(dir, "hooks.json"), NewUIApprover(func(event string, data ...interface{}) {
		t.Errorf("approver should not be invoked for unmatched request, got event %s", event)
	}))
	if err != nil {
		t.Fatal(err)
	}
	d := in.Evaluate(Request{HookPoint: HookSessionAppend, TabID: "t1", ToolName: "session.append", ToolInput: "hello"})
	if d.Verdict != VAllow {
		t.Fatalf("want allow fallback, got %+v", d)
	}
}

// 回归：规则命中 approve 时才进交互审批
func TestMatchedApproveStillInteractive(t *testing.T) {
	dir := t.TempDir()
	var ua *UIApprover
	ua = NewUIApprover(func(event string, data ...interface{}) {
		// 模拟前端异步裁决 allow
		go func() { ua.Resolve("apr-1", true, "ok") }()
	})
	in, err := NewInterceptor(filepath.Join(dir, "hooks.json"), ua)
	if err != nil {
		t.Fatal(err)
	}
	if err := in.SaveRules([]Rule{{Name: "ask", HookPoint: HookToolBefore, Scope: ScopeGlobal, Verdict: VApprove}}); err != nil {
		t.Fatal(err)
	}
	d := in.Evaluate(Request{HookPoint: HookToolBefore, ToolName: "run_command", ToolInput: "anything"})
	if d.Verdict != VAllow {
		t.Fatalf("want allow after interactive approve, got %+v", d)
	}
}