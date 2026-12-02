package skills

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeSkill(t *testing.T, dir, file, content string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScanAndFrontMatter(t *testing.T) {
	dir := filepath.Join(t.TempDir(), ".nex-a", "skills")
	writeSkill(t, dir, "taste.md", "---\nname: taste-check\ndescription: 五档视觉检查\n---\n\n# body here\n")
	writeSkill(t, dir, "nofm.md", "# no front matter\n")
	s := NewStore(filepath.Dir(filepath.Dir(dir))) // workDir
	all, err := s.Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Fatalf("want 2, got %d", len(all))
	}
	byName := map[string]Skill{}
	for _, sk := range all {
		byName[sk.Name] = sk
	}
	if byName["taste-check"].Description != "五档视觉检查" {
		t.Fatalf("desc: %+v", byName["taste-check"])
	}
	if byName["nofm"].Name != "nofm" {
		t.Fatalf("fallback name: %+v", byName["nofm"])
	}
}

func TestEnabledPersistenceAndManifest(t *testing.T) {
	work := t.TempDir()
	dir := filepath.Join(work, ".nex-a", "skills")
	writeSkill(t, dir, "a.md", "---\nname: alpha\ndescription: skill a\n---\nbody a\n")
	writeSkill(t, dir, "b.md", "---\nname: beta\ndescription: skill b\n---\nbody b\n")
	s := NewStore(work)
	if s.Manifest() != "" {
		t.Fatal("empty manifest before enable")
	}
	if err := s.SetEnabled("alpha", true); err != nil {
		t.Fatal(err)
	}
	m := s.Manifest()
	if !strings.Contains(m, "alpha") || strings.Contains(m, "beta") {
		t.Fatalf("manifest: %q", m)
	}
	// 重开持久化生效
	s2 := NewStore(work)
	if s2.Manifest() == "" {
		t.Fatal("enabled state lost after reopen")
	}
	if err := s2.SetEnabled("alpha", false); err != nil {
		t.Fatal(err)
	}
	if s2.Manifest() != "" {
		t.Fatal("disable failed")
	}
}

func TestLoad(t *testing.T) {
	work := t.TempDir()
	dir := filepath.Join(work, ".nex-a", "skills")
	writeSkill(t, dir, "x.md", "---\nname: xray\ndescription: d\n---\nfull body 123\n")
	s := NewStore(work)
	got, err := s.Load("xray")
	if err != nil || !strings.Contains(got, "full body 123") {
		t.Fatalf("load: %v %q", err, got)
	}
	if _, err := s.Load("missing"); err == nil {
		t.Fatal("missing must error")
	}
}

func TestNoDir(t *testing.T) {
	s := NewStore(filepath.Join(t.TempDir(), "nope"))
	all, err := s.Scan()
	if err != nil || len(all) != 0 {
		t.Fatalf("missing dir: %v %d", err, len(all))
	}
	if s.Manifest() != "" {
		t.Fatal("manifest must be empty")
	}
}
