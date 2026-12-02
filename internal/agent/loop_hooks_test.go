package agent

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hj/nex-a-promax/internal/approval"
)

func TestSessionAppendDeny(t *testing.T) {
	dir := t.TempDir()
	ic, err := approval.NewInterceptor(filepath.Join(dir, "hooks.json"), nil)
	if err != nil {
		t.Fatal(err)
	}
	rules := []approval.Rule{{
		Name: "block-secret", HookPoint: approval.HookSessionAppend, Scope: approval.ScopeGlobal,
		InputContains: "TOPSECRET", Verdict: approval.VDeny, Reason: "secret leakage",
	}}
	if err := ic.SaveRules(rules); err != nil {
		t.Fatal(err)
	}
	l := &Loop{tools: fakeExec{}, Approval: ic}
	sess, err := OpenSession(filepath.Join(dir, "sessions"), "tab1")
	if err != nil {
		t.Fatal(err)
	}
	errRun := l.RunTurnForTab(context.Background(), sess, "tab1", "hello TOPSECRET now")
	if errRun == nil || !strings.Contains(errRun.Error(), "session append denied") {
		t.Fatalf("want deny: %v", errRun)
	}
	// 正常消息不拦（走到 provider/key 检查才失败）
	errRun2 := l.RunTurnForTab(context.Background(), sess, "tab1", "hello normal")
	if errRun2 != nil && strings.Contains(errRun2.Error(), "session append denied") {
		t.Fatal("normal text must not be denied")
	}
}

func TestProviderRequestDeny(t *testing.T) {
	dir := t.TempDir()
	ic, err := approval.NewInterceptor(filepath.Join(dir, "hooks.json"), nil)
	if err != nil {
		t.Fatal(err)
	}
	rules := []approval.Rule{{
		Name: "block-provider", HookPoint: approval.HookProviderReq, Scope: approval.ScopeGlobal,
		Verdict: approval.VDeny, Reason: "provider locked",
	}}
	if err := ic.SaveRules(rules); err != nil {
		t.Fatal(err)
	}
	l := &Loop{tools: fakeExec{}, Approval: ic}
	sess, err := OpenSession(filepath.Join(dir, "sessions"), "tab1")
	if err != nil {
		t.Fatal(err)
	}
	errRun := l.RunTurnForTab(context.Background(), sess, "tab1", "hi")
	if errRun == nil || !strings.Contains(errRun.Error(), "provider request denied") {
		t.Fatalf("want provider deny: %v", errRun)
	}
}
