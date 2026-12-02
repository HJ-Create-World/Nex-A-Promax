package daily

import (
	"os"
	"strings"
	"testing"
)

func TestExportHTML(t *testing.T) {
	r := &Report{
		Day: "2026-12-02",
		Content: "# 日报\n## GitHub\n- repo/a: hot\n\nplain line\n",
		ItemCount: 1,
		Sources: "github",
		GeneratedAt: "2026-12-02T10:00:00Z",
	}
	dir := t.TempDir()
	p, err := ExportHTML(r, dir)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(p)
	s := string(raw)
	for _, want := range []string{"charset=\"utf-8\"", "<h2>GitHub</h2>", "<li>repo/a: hot</li>", "<p>plain line</p>", "2026-12-02"} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q in %s", want, p)
		}
	}
	// CJK 原样
	if !strings.Contains(s, "日报") {
		t.Fatal("CJK lost")
	}
	// nil 报错
	if _, err := ExportHTML(nil, dir); err == nil {
		t.Fatal("want nil error")
	}
}
