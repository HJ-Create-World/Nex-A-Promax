package memory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeBundle(t *testing.T, path string, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// 导出→清空→导入闭环：条目回来
func TestExportImportRoundTrip(t *testing.T) {
	dataDir := t.TempDir()
	workDir := t.TempDir()
	st := NewStore(dataDir, workDir)
	if err := st.Add(Global, "偏好", "喜欢简洁回复"); err != nil {
		t.Fatal(err)
	}
	if err := st.Add(Project, "事实", "项目用 Go 1.27"); err != nil {
		t.Fatal(err)
	}
	bundle := filepath.Join(dataDir, "bundle.json")
	n, err := st.ExportAll(bundle)
	if err != nil || n != 2 {
		t.Fatalf("export n=%d err=%v", n, err)
	}
	// 新 store（模拟另一台机器/项目）
	st2 := NewStore(t.TempDir(), t.TempDir())
	n2, err := st2.ImportAll(bundle, true)
	if err != nil || n2 != 2 {
		t.Fatalf("import n=%d err=%v", n2, err)
	}
	g, _ := st2.List(Global)
	p, _ := st2.List(Project)
	if len(g) != 1 || len(p) != 1 {
		t.Fatalf("g=%d p=%d", len(g), len(p))
	}
}

// 重复导入幂等（去重）
func TestImportDedup(t *testing.T) {
	dataDir := t.TempDir()
	workDir := t.TempDir()
	st := NewStore(dataDir, workDir)
	if err := st.Add(Global, "偏好", "喜欢简洁回复"); err != nil {
		t.Fatal(err)
	}
	bundle := filepath.Join(dataDir, "bundle.json")
	st.ExportAll(bundle)
	first, _ := st.ImportAll(bundle, true)
	second, _ := st.ImportAll(bundle, true)
	if first != 0 || second != 0 {
		t.Fatalf("first=%d second=%d want 0/0 (already present)", first, second)
	}
}

// merge=false 清空导入
func TestImportReplace(t *testing.T) {
	dataDir := t.TempDir()
	st := NewStore(dataDir, t.TempDir())
	st.Add(Global, "旧", "旧条目A")
	bundle := filepath.Join(dataDir, "b.json")
	body := `{"exportedAt":"2026-01-01T00:00:00Z","layers":{"global":[{"section":"新","text":"新条目B"}],"project":[]}}`
	writeBundle(t, bundle, body)
	n, err := st.ImportAll(bundle, false)
	if err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	g, _ := st.List(Global)
	if len(g) != 1 || !strings.Contains(g[0].Text, "新条目B") {
		t.Fatalf("g=%v", g)
	}
}