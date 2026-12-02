package provider

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveLoadRoundtrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "providers.json")
	r := NewRegistry()
	for _, p := range BuiltinPresets {
		r.Register(p)
	}
	if err := r.Upsert(ProviderConfig{ID: "custom1", Name: "C1", Wire: WireOpenAICompat, BaseURL: "https://x/v1", Model: "m1"}); err != nil {
		t.Fatal(err)
	}
	if err := r.SetDefaultForTab("custom1"); err != nil {
		t.Fatal(err)
	}
	if err := r.SaveTo(path); err != nil {
		t.Fatal(err)
	}
	r2 := NewRegistry()
	for _, p := range BuiltinPresets {
		r2.Register(p)
	}
	if err := r2.LoadFrom(path); err != nil {
		t.Fatal(err)
	}
	c, err := r2.Get("custom1")
	if err != nil || c.Model != "m1" || c.BaseURL != "https://x/v1" {
		t.Fatalf("custom lost after load: %+v err=%v", c, err)
	}
	if d, err := r2.Default(); err != nil || d.ID != "custom1" {
		t.Fatalf("default not restored: %+v err=%v", d, err)
	}
	// builtin 不落盘
	b, _ := os.ReadFile(path)
	if string(b) == "" {
		t.Fatal("file empty")
	}
}

func TestLoadMissingFile(t *testing.T) {
	r := NewRegistry()
	if err := r.LoadFrom(filepath.Join(t.TempDir(), "nope.json")); err != nil {
		t.Fatal("missing file should not error", err)
	}
}