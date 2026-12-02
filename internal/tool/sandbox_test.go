package tool

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestResolveWorkspaceEscape(t *testing.T) {
	b := NewBuiltin(t.TempDir())
	// 相对路径逃逸
	if _, err := b.resolve("../outside.txt"); err == nil {
		t.Fatal("relative escape must fail")
	}
	// 绝对路径出界
	if _, err := b.resolve("C:\\Windows\\system32\\cmd.exe"); err == nil {
		t.Fatal("absolute outside must fail")
	}
	// 工作目录内绝对路径 OK
	inside := filepath.Join(b.WorkDir, "a.txt")
	fp, err := b.resolve(inside)
	if err != nil || fp != filepath.Clean(inside) {
		t.Fatalf("inside abs failed: %v %s", err, fp)
	}
	// 相对 OK
	fp2, err := b.resolve("sub/dir.txt")
	if err != nil || !strings.HasPrefix(fp2, b.WorkDir) {
		t.Fatalf("relative failed: %v %s", err, fp2)
	}
	// 空路径 = WorkDir
	fp3, err := b.resolve("")
	if err != nil || fp3 != b.WorkDir {
		t.Fatalf("empty failed: %v %s", err, fp3)
	}
}

func TestFileToolsRejectEscape(t *testing.T) {
	dir := t.TempDir()
	b := NewBuiltin(dir)
	if _, err := b.Execute(context.Background(), "read_file", `{"path":"../secret.txt"}`); err == nil {
		t.Fatal("read escape must fail")
	}
	if _, err := b.Execute(context.Background(), "write_file", `{"path":"../evil.txt","content":"x"}`); err == nil {
		t.Fatal("write escape must fail")
	}
	// 正常写入仍可用
	out, err := b.Execute(context.Background(), "write_file", `{"path":"ok/note.txt","content":"hi"}`)
	if err != nil || !strings.Contains(out, "written") {
		t.Fatalf("normal write broken: %v %s", err, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "ok", "note.txt")); err != nil {
		t.Fatalf("file not created: %v", err)
	}
}

func TestRunCommandEnvSanitized(t *testing.T) {
	dir := t.TempDir()
	b := NewBuiltin(dir)
	// 设一个秘密变量再跑：子进程看不到
	t.Setenv("NEXA_SECRET_TOKEN", "supersecret")
	out, err := b.Execute(context.Background(), "run_command", `{"command":"echo %NEXA_SECRET_TOKEN%"}`)
	if err != nil {
		t.Fatalf("run failed: %v", err)
	}
	if strings.Contains(out, "supersecret") {
		t.Fatalf("secret leaked into subprocess: %s", out)
	}
}

func TestRunCommandTimeoutCap(t *testing.T) {
	dir := t.TempDir()
	b := NewBuiltin(dir)
	start := time.Now()
	// timeout_ms 传 999999999 应被钳到 600000……这里用 sleep 5s 验证基本超时路径（避免测试太慢只验证钳位逻辑走 get）
	_, err := b.Execute(context.Background(), "run_command", `{"command":"ping -n 30 127.0.0.1 > nul","timeout_ms":2000}`)
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if d := time.Since(start); d > 10*time.Second {
		t.Fatalf("timeout not enforced: %v", d)
	}
}

func TestTruncateOutput(t *testing.T) {
	big := strings.Repeat("x", 2<<16)
	got := truncateOutput(big)
	if len(got) > (1<<16)+100 {
		t.Fatalf("not truncated: %d", len(got))
	}
	if !strings.Contains(got, "truncated") {
		t.Fatal("missing marker")
	}
}
