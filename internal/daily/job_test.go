package daily

import (
	"context"
	"database/sql"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func TestDailyJobRun(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("CREATE TABLE daily_reports (report_id INTEGER PRIMARY KEY AUTOINCREMENT, day TEXT NOT NULL UNIQUE, content TEXT NOT NULL, item_count INTEGER NOT NULL DEFAULT 0, sources TEXT NOT NULL DEFAULT '', generated_at TEXT NOT NULL DEFAULT (datetime('now')))"); err != nil {
		t.Fatal(err)
	}
	engine := NewEngine(&fakeSource{name: "test", items: []Item{
		{Source: "test", Title: "item one", At: time.Now()},
	}})
	st := NewReportStore(db)
	j := &DailyJob{Engine: engine, Store: st, Clock: func() time.Time {
		return time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	}}
	if err := j.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	r, err := st.GetReport("2026-12-02")
	if err != nil {
		t.Fatal(err)
	}
	if r.ItemCount != 1 || r.Sources != "test" {
		t.Fatalf("report: %+v", r)
	}
	if !contains(r.Content, "item one") {
		t.Fatalf("content: %s", r.Content)
	}
	// 二次跑批覆盖
	if err := j.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	list, _ := st.ListReports(5)
	if len(list) != 1 {
		t.Fatalf("upsert failed: %d reports", len(list))
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || indexStr(s, sub) >= 0)
}

func indexStr(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
