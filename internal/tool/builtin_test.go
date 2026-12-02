package tool

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBuiltinTools(t *testing.T) {
	dir := t.TempDir()
	b := NewBuiltin(dir)

	// write_file
	res, err := b.Execute(context.Background(), "write_file", `{"path":"a/b.txt","content":"hello"}`)
	if err != nil || !strings.Contains(res, "written") {
		t.Fatalf("write_file: %v %s", err, res)
	}

	// read_file
	res, err = b.Execute(context.Background(), "read_file", `{"path":"a/b.txt"}`)
	if err != nil || res != "hello" {
		t.Fatalf("read_file: %v %q", err, res)
	}

	// list_dir
	res, err = b.Execute(context.Background(), "list_dir", `{"path":"a"}`)
	if err != nil || !strings.Contains(res, "b.txt") {
		t.Fatalf("list_dir: %v %q", err, res)
	}

	// run_command
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res, err = b.Execute(ctx, "run_command", `{"command":"echo promax"}`)
	if err != nil || !strings.Contains(res, "promax") {
		t.Fatalf("run_command: %v %q", err, res)
	}

	// unknown tool
	if _, err := b.Execute(ctx, "nope", "{}"); err == nil {
		t.Fatal("expected unknown tool error")
	}
}

func TestDefinitions(t *testing.T) {
	b := NewBuiltin(".")
	defs := b.Definitions()
	if len(defs) != 4 {
		t.Fatalf("expected 4 tools, got %d", len(defs))
	}
	names := map[string]bool{}
	for _, d := range defs {
		names[d.Name] = true
	}
	for _, want := range []string{"read_file", "write_file", "list_dir", "run_command"} {
		if !names[want] {
			t.Fatalf("missing tool %s", want)
		}
	}
	_ = os.Getwd
	_ = filepath.Separator
}
