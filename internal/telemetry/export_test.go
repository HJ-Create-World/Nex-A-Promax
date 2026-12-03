package telemetry

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExportCSV(t *testing.T) {
	tmp := t.TempDir()
	c := NewCounter(filepath.Join(tmp, "tele.json"))
	if err := c.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	if err := c.Count("tool.shell", "tab1"); err != nil {
		t.Fatal(err)
	}
	if err := c.Count("tool.shell", "tab2"); err != nil {
		t.Fatal(err)
	}
	if err := c.Count("provider.call", "tab1"); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(tmp, "export.csv")
	rows, err := c.ExportCSV(out)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(out)
	s := string(b)
	if !strings.HasPrefix(s, "section,key,count") {
		t.Fatalf("bad header: %q", s[:20])
	}
	// 2 name 行 + 至少 1 daily 行
	if rows < 3 {
		t.Fatalf("rows=%d want >=3", rows)
	}
	if !strings.Contains(s, "name,tool.shell,2") || !strings.Contains(s, "name,provider.call,1") {
		t.Fatalf("missing name rows: %s", s)
	}
	if !strings.Contains(s, "daily,") {
		t.Fatalf("missing daily rows: %s", s)
	}
}

func TestCSVFieldEscaping(t *testing.T) {
	if got := csvField("a,b"); got != `"a,b"` {
		t.Fatalf("got %q", got)
	}
	if got := csvField("plain"); got != "plain" {
		t.Fatalf("got %q", got)
	}
	if got := csvField(`say "hi"`); got != `"say ""hi"""` {
		t.Fatalf("got %q", got)
	}
}