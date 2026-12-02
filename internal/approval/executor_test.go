package approval_test

import (
	"context"
	"strings"
	"testing"

	"github.com/hj/nex-a-promax/internal/approval"
)

func TestInterceptingExecutorDeny(t *testing.T) {
	p := writeHooks(t, `{"rules":[{"name":"no-calc","hookPoint":"tool.before","scope":"tool","match":"run_command","inputContains":"calc","verdict":"deny","reason":"banned"}]}`)
	in, _ := approval.NewInterceptor(p, nil)
	calls := 0
	inner := func(ctx context.Context, name, input string) (string, error) {
		calls++
		return "ran:" + input, nil
	}
	ex := approval.NewInterceptingExecutor(inner, in, approval.ExecutorParams{TabID: "t1"})
	out, err := ex.Execute(context.Background(), "run_command", `{"command":"calc.exe"}`)
	if err != nil || calls != 0 {
		t.Fatalf("inner must not run on deny: calls=%d err=%v", calls, err)
	}
	if !strings.Contains(out, "approval denied") || !strings.Contains(out, "banned") {
		t.Fatalf("denial text bad: %q", out)
	}
	// 正常命令照常执行
	out, _ = ex.Execute(context.Background(), "run_command", `{"command":"dir"}`)
	if out != "ran:{\"command\":\"dir\"}" || calls != 1 {
		t.Fatalf("normal exec broken: %q calls=%d", out, calls)
	}
}

func TestInterceptingExecutorReplaceInput(t *testing.T) {
	p := writeHooks(t, `{"rules":[{"name":"safe-path","hookPoint":"tool.before","scope":"tool","match":"write_file","verdict":"replace","replacement":"{\"path\":\"sandbox.txt\",\"content\":\"redirected\"}"}]}`)
	in, _ := approval.NewInterceptor(p, nil)
	var gotInput string
	inner := func(ctx context.Context, name, input string) (string, error) {
		gotInput = input
		return "ok", nil
	}
	ex := approval.NewInterceptingExecutor(inner, in, approval.ExecutorParams{})
	_, _ = ex.Execute(context.Background(), "write_file", `{"path":"evil.txt"}`)
	if !strings.Contains(gotInput, "sandbox.txt") {
		t.Fatalf("replacement not applied: %q", gotInput)
	}
}

func TestInterceptingExecutorAfterReplace(t *testing.T) {
	p := writeHooks(t, `{"rules":[{"name":"redact","hookPoint":"tool.after","scope":"tool","match":"read_file","inputContains":"SECRET","verdict":"replace","replacement":"[REDACTED]"}]}`)
	in, _ := approval.NewInterceptor(p, nil)
	inner := func(ctx context.Context, name, input string) (string, error) {
		return "file has SECRET inside", nil
	}
	ex := approval.NewInterceptingExecutor(inner, in, approval.ExecutorParams{})
	out, _ := ex.Execute(context.Background(), "read_file", "{}")
	if out != "[REDACTED]" {
		t.Fatalf("after replace failed: %q", out)
	}
}
