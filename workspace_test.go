package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestListWorkspaceDirs(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "beta"), 0o755)
	os.MkdirAll(filepath.Join(dir, "alpha"), 0o755)
	os.WriteFile(filepath.Join(dir, "readme.md"), []byte("hi"), 0o644)
	os.WriteFile(filepath.Join(dir, ".hidden"), []byte("x"), 0o644)
	a := &App{}
	out, err := a.ListWorkspaceDirsForTab(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"alpha/", "beta/", "readme.md"}
	if len(out) != len(want) {
		t.Fatalf("got %v, want %v", out, want)
	}
	for i := range want {
		if out[i] != want[i] {
			t.Fatalf("got %v, want %v", out, want)
		}
	}
	if _, err := a.ListWorkspaceDirsForTab(filepath.Join(dir, "nope")); err == nil {
		t.Fatal("should reject missing dir")
	}
}

func TestRememberWorkspace(t *testing.T) {
	a := &App{dataDir: t.TempDir()}
	a.rememberWorkspace("C:/a")
	a.rememberWorkspace("C:/b")
	a.rememberWorkspace("C:/a")
	if len(a.wsList) != 2 || a.wsList[0] != "C:/a" {
		t.Fatalf("wsList = %v", a.wsList)
	}
	// 持久化文件存在
	if _, err := os.Stat(filepath.Join(a.dataDir, "workspaces.json")); err != nil {
		t.Fatal(err)
	}
}