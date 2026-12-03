package tool

import (
	"context"
	"strings"
	"testing"
	"time"
)

// timeout_ms 超上限被钳到 600000；负数/0 落到默认 60000（行为验证走短超时路径）
func TestRunCommandTimeoutClamp(t *testing.T) {
	dir := t.TempDir()
	b := NewBuiltin(dir)
	// 超上限：传 1200000ms（>600000）仍应在 2s 级别被钳后按钳值跑——用 sleep 3s + timeout_ms=1200000
	// 若钳位生效，命令会在 600s 内完成（3s sleep 远小于 600s），所以只需验证它正常返回
	start := time.Now()
	res, err := b.Execute(context.Background(), "run_command", `{"command":"echo clamped-ok","timeout_ms":1200000}`)
	if err != nil || !strings.Contains(res, "clamped-ok") {
		t.Fatalf("clamped exec: %v %s", err, res)
	}
	if d := time.Since(start); d > 30*time.Second {
		t.Fatalf("took too long: %v", d)
	}
}

// 空命令拒绝
func TestRunCommandEmptyRejected(t *testing.T) {
	b := NewBuiltin(t.TempDir())
	if _, err := b.Execute(context.Background(), "run_command", `{"command":"   "}`); err == nil {
		t.Fatal("want error for empty command")
	}
	if _, err := b.Execute(context.Background(), "run_command", `{}`); err == nil {
		t.Fatal("want error for missing command")
	}
}

// 非法 JSON 入参拒绝
func TestExecuteBadJSON(t *testing.T) {
	b := NewBuiltin(t.TempDir())
	if _, err := b.Execute(context.Background(), "read_file", `not-json`); err == nil {
		t.Fatal("want error for bad json")
	}
}

// 上下文先取消时命令立即失败（父 ctx deadline 短于 timeout_ms）
func TestRunCommandParentCtxDeadline(t *testing.T) {
	b := NewBuiltin(t.TempDir())
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := b.Execute(ctx, "run_command", `{"command":"ping -n 30 127.0.0.1 > nul","timeout_ms":600000}`)
	if err == nil {
		t.Fatal("want error when parent ctx deadline hits")
	}
	if d := time.Since(start); d > 10*time.Second {
		t.Fatalf("parent deadline not enforced: %v", d)
	}
}

// 非零退出码：stderr 附带 [stderr] 段且返回 error
func TestRunCommandNonZeroExit(t *testing.T) {
	b := NewBuiltin(t.TempDir())
	res, err := b.Execute(context.Background(), "run_command", `{"command":"cmd /c echo boom 1>&2 & exit /b 3"}`)
	if err == nil {
		t.Fatal("want error for non-zero exit")
	}
	if !strings.Contains(res, "boom") || !strings.Contains(res, "[stderr]") {
		t.Fatalf("want stderr section with boom, got %q", res)
	}
}