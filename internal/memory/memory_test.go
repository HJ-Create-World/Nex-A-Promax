package memory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAddListDedupe(t *testing.T) {
	st := NewStore(t.TempDir(), t.TempDir())
	if err := st.Add(Global, "Preferences", "likes dark theme"); err != nil {
		t.Fatal(err)
	}
	_ = st.Add(Global, "Preferences", "likes dark theme") // dup, no-op
	_ = st.Add(Global, "Preferences", "LIKES DARK THEME") // fold-dup, no-op
	hits, err := st.List(Global)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 {
		t.Fatalf("dedupe failed: %+v", hits)
	}
}

func TestProjectLayerSeparate(t *testing.T) {
	st := NewStore(t.TempDir(), t.TempDir())
	_ = st.Add(Global, "P", "global fact")
	_ = st.Add(Project, "P", "project fact")
	g, _ := st.List(Global)
	p, _ := st.List(Project)
	if len(g) != 1 || len(p) != 1 {
		t.Fatalf("layers mixed: g=%v p=%v", g, p)
	}
	if !strings.Contains(g[0].Text, "global") || !strings.Contains(p[0].Text, "project") {
		t.Fatal("wrong layer content")
	}
}

func TestRecallScoring(t *testing.T) {
	st := NewStore(t.TempDir(), t.TempDir())
	_ = st.Add(Project, "Database", "uses sqlite for task events")
	_ = st.Add(Project, "Build", "build with pnpm and wails")
	_ = st.Add(Global, "User", "prefers Chinese replies")
	
	hits := st.Recall([]string{"sqlite"}, 10)
	if len(hits) != 1 || !strings.Contains(hits[0].Text, "sqlite") {
		t.Fatalf("recall sqlite: %+v", hits)
	}
	
	// 双词命中排前
	_ = st.Add(Project, "Database", "sqlite events indexed by offset")
	hits = st.Recall([]string{"sqlite", "events"}, 10)
	if len(hits) < 2 {
		t.Fatalf("recall two words: %+v", hits)
	}
	if !strings.Contains(hits[0].Text, "indexed") {
		t.Fatalf("double-hit should rank first: %+v", hits)
	}
}

func TestPersistenceRoundTrip(t *testing.T) {
	dataDir := t.TempDir()
	st := NewStore(dataDir, t.TempDir())
	_ = st.Add(Global, "S", "persist me")

	// 文件确实存在且格式正确
	b, err := os.ReadFile(filepath.Join(dataDir, "MEMORY.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "## S") || !strings.Contains(string(b), "- persist me") {
		t.Fatalf("bad file: %q", string(b))
	}

	// 新 Store 读回
	st2 := NewStore(dataDir, t.TempDir())
	hits, _ := st2.List(Global)
	if len(hits) != 1 || hits[0].Text != "persist me" {
		t.Fatalf("round trip: %+v", hits)
	}
}

func TestTruncateAndDelete(t *testing.T) {
	st := NewStore(t.TempDir(), t.TempDir())
	st.MaxEntriesPerLayer = 3
	for i := 0; i < 5; i++ {
		_ = st.Add(Global, "G", "entry-" + string(rune(97+i))) // a..e
	}
	hits, _ := st.List(Global)
	if len(hits) != 3 {
		t.Fatalf("truncate failed: %+v", hits)
	}
	// 最旧的 a/b 被淘汰，剩 c/d/e
	if hits[0].Text != "entry-c" {
		t.Fatalf("oldest-first evict wrong: %+v", hits)
	}
	_ = st.Delete(Global, "entry-d")
	hits, _ = st.List(Global)
	if len(hits) != 2 {
		t.Fatalf("delete failed: %+v", hits)
	}
}