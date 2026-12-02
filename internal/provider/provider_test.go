package provider

import (
	"path/filepath"
	"testing"
)

func TestRegistry(t *testing.T) {
	r := NewRegistry()
	if _, err := r.Default(); err == nil {
		t.Fatal("expected error on empty registry")
	}
	for _, p := range BuiltinPresets {
		r.Register(p)
	}
	d, err := r.Default()
	if err != nil || d.ID != "deepseek" {
		t.Fatalf("default wrong: %+v err=%v", d, err)
	}
	if err := r.SetDefaultForTab("glm"); err != nil {
		t.Fatal(err)
	}
	d, _ = r.Default()
	if d.ID != "glm" {
		t.Fatal("SetDefault failed")
	}
	if err := r.SetDefaultForTab("nope"); err == nil {
		t.Fatal("expected error for unknown provider")
	}
	if len(r.List()) != len(BuiltinPresets) {
		t.Fatal("List count mismatch")
	}
}

func TestFileKeyStore(t *testing.T) {
	ks := NewFileKeyStore(t.TempDir())
	if err := ks.Set("deepseek", "sk-test-123"); err != nil {
		t.Fatal(err)
	}
	got, err := ks.Get("deepseek")
	if err != nil || got != "sk-test-123" {
		t.Fatalf("get: %q err=%v", got, err)
	}
	if _, err := ks.Get("glm"); err == nil {
		t.Fatal("expected error for missing key")
	}
	if err := ks.Delete("deepseek"); err != nil {
		t.Fatal(err)
	}
	if _, err := ks.Get("deepseek"); err == nil {
		t.Fatal("expected error after delete")
	}
	_ = filepath.Join
}
