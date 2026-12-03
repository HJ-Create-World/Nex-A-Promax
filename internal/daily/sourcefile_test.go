package daily

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestSourceFileAddRemove(t *testing.T) {
	f := NewSourceFile(t.TempDir())
	if err := f.Add("news", "https://example.com/rss.xml", false); err != nil {
		t.Fatal(err)
	}
	list := f.Load()
	if len(list) != 1 || list[0].Name != "news" || list[0].URL != "https://example.com/rss.xml" {
		t.Fatalf("got %+v", list)
	}
	// 同名覆盖
	if err := f.Add("news", "https://example.com/v2.xml", false); err != nil {
		t.Fatal(err)
	}
	if list := f.Load(); len(list) != 1 || list[0].URL != "https://example.com/v2.xml" {
		t.Fatalf("replace failed: %+v", list)
	}
	if err := f.Remove("news"); err != nil {
		t.Fatal(err)
	}
	if err := f.Remove("ghost"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("want not found, got %v", err)
	}
}

func TestSourceFileValidation(t *testing.T) {
	f := NewSourceFile(t.TempDir())
	if err := f.Add("", "https://x.com/rss", false); err == nil {
		t.Fatal("want name error")
	}
	if err := f.Add("bad", "ftp://x.com/rss", false); err == nil {
		t.Fatal("want scheme error")
	}
	if err := f.Add("bad2", "not-a-url", false); err == nil {
		t.Fatal("want parse error")
	}
}

func TestEngineAddSource(t *testing.T) {
	e := NewEngine(&GitHubTrendingSource{Language: "go"})
	e.AddSource(&RSSSource{SrcName: "custom", URL: "https://example.com/rss.xml"})
	// Collect 网络失败应被容忍（errors 里），只验证不 panic
	_, errs := e.Collect(context.Background(), time.Now().Add(-time.Hour))
	if len(errs) == 0 {
		t.Log("no errors (network available?) - ok either way")
	}
}