package approval

import (
	"os"
	"path/filepath"
	"testing"
)

// BOM 的 hooks.json（Windows PowerShell Set-Content utf8 产物）必须能加载
func TestLoadBOMHooksJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hooks.json")
	bom := []byte("\xef\xbb\xbf")
	bom = append(bom, []byte(`{"rules":[{"name":"r1","hookPoint":"tool.before","scope":"tool","match":"shell","verdict":"deny"}]}`)...)
	if err := os.WriteFile(path, bom, 0o644); err != nil {
		t.Fatal(err)
	}
	in, err := NewInterceptor(path, nil)
	if err != nil {
		t.Fatalf("BOM json rejected: %v", err)
	}
	if len(in.Rules()) != 1 {
		t.Fatalf("rules=%d want 1", len(in.Rules()))
	}
}

// MustInterceptor：坏文件不崩，返回空规则
func TestMustInterceptorBadFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hooks.json")
	_ = os.WriteFile(path, []byte("{not json"), 0o644)
	in := MustInterceptor(path, nil)
	if in == nil {
		t.Fatal("nil interceptor")
	}
	if len(in.Rules()) != 0 {
		t.Fatalf("rules=%d want 0", len(in.Rules()))
	}
}