package daily

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

type fakeSource struct {
	name  string
	items []Item
	err   error
}

func (f *fakeSource) Name() string { return f.name }
func (f *fakeSource) Fetch(ctx context.Context, since time.Time) ([]Item, error) {
	return f.items, f.err
}

func TestEngineCollectAndWeight(t *testing.T) {
	e := NewEngine(
		&fakeSource{name: "a", items: []Item{{Source: "a", Title: "A1", At: time.Now()}}},
		&fakeSource{name: "b", items: []Item{{Source: "b", Title: "B1", At: time.Now()}}},
		&fakeSource{name: "bad", err: fmt.Errorf("network down")},
	)
	items, errs := e.Collect(context.Background(), time.Time{})
	if len(items) != 2 {
		t.Fatalf("items: %d", len(items))
	}
	if len(errs) != 1 || !strings.Contains(errs[0], "network down") {
		t.Fatalf("errs: %v", errs)
	}
	// 自学习：b 采纳 → 权重升，排序 b 在前
	e.Learn("b", FeedbackAdopted)
	if e.Weight("b") != 1.1 {
		t.Fatalf("weight b: %f", e.Weight("b"))
	}
	items, _ = e.Collect(context.Background(), time.Time{})
	if items[0].Source != "b" {
		t.Fatalf("order: %s first", items[0].Source)
	}
	// 忽略惩罚下限
	for i := 0; i < 20; i++ {
		e.Learn("a", FeedbackIgnored)
	}
	if e.Weight("a") != 0.1 {
		t.Fatalf("weight a floor: %f", e.Weight("a"))
	}
}

func TestRender(t *testing.T) {
	now := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	md := Render(now, []Item{
		{Source: "rss", Title: "T1", URL: "https://x", Note: "note here"},
		{Source: "rss", Title: "T2"},
		{Source: "gh", Title: "repo/one", URL: "https://g"},
	}, []string{"gh: timeout"})
	for _, want := range []string{"# Daily Report — 2026-12-02", "## rss (2)", "## gh (1)", "T1 — https://x", "note here", "## Errors", "gh: timeout"} {
		if !strings.Contains(md, want) {
			t.Fatalf("missing %q in:\n%s", want, md)
		}
	}
	empty := Render(now, nil, nil)
	if !strings.Contains(empty, "No items collected") {
		t.Fatalf("empty: %s", empty)
	}
}

func TestReportStore(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("CREATE TABLE daily_reports (report_id INTEGER PRIMARY KEY AUTOINCREMENT, day TEXT NOT NULL UNIQUE, content TEXT NOT NULL, item_count INTEGER NOT NULL DEFAULT 0, sources TEXT NOT NULL DEFAULT '', generated_at TEXT NOT NULL DEFAULT (datetime('now')))"); err != nil {
		t.Fatal(err)
	}
	s := NewReportStore(db)
	if err := s.SaveReport("2026-12-02", "# day report", 3, "rss,gh"); err != nil {
		t.Fatal(err)
	}
	// UPSERT 覆盖
	if err := s.SaveReport("2026-12-02", "# updated", 5, "rss"); err != nil {
		t.Fatal(err)
	}
	r, err := s.GetReport("2026-12-02")
	if err != nil {
		t.Fatal(err)
	}
	if r.Content != "# updated" || r.ItemCount != 5 {
		t.Fatalf("report: %+v", r)
	}
	if _, err := s.GetReport("1999-01-01"); err == nil {
		t.Fatal("want error for missing day")
	}
	list, err := s.ListReports(10)
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %v %v", list, err)
	}
}

func TestRSSSourceParse(t *testing.T) {
	// 本地 httptest 风格：直接喂 XML 到解析逻辑——通过内嵌 http server
	xml2 := `<?xml version="1.0"?>
<rss><channel><title>t</title>
<item><title>Release v2.0</title><link>https://example.com/rel</link><pubDate>Tue, 02 Dec 2026 09:00:00 GMT</pubDate><description>A new release</description></item>
</channel></rss>`
	// RSSSource.Fetch 走 HTTP——用本地测试服务器
	srv := startTestServer(t, xml2)
	src := &RSSSource{SrcName: "test", URL: srv.URL}
	items, err := src.Fetch(context.Background(), time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Title != "Release v2.0" || items[0].URL != "https://example.com/rel" {
		t.Fatalf("items: %+v", items)
	}
	// since 过滤
	items, err = src.Fetch(context.Background(), time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC))
	if err != nil || len(items) != 0 {
		t.Fatalf("since filter: %v %v", items, err)
	}
}

func TestAtomParse(t *testing.T) {
	atom := `<?xml version="1.0"?>
<feed xmlns="http://www.w3.org/2005/Atom">
<entry><title>Atom entry</title><link href="https://a.example/1"/><updated>2026-12-02T08:00:00Z</updated><summary>sum text</summary></entry>
</feed>`
	srv := startTestServer(t, atom)
	src := &RSSSource{SrcName: "atom", URL: srv.URL}
	items, err := src.Fetch(context.Background(), time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Title != "Atom entry" || items[0].URL != "https://a.example/1" {
		t.Fatalf("items: %+v", items)
	}
}
