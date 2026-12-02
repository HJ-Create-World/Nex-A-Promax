package store

import (
	"testing"
	"time"
)

func TestUsageRecordAndRollup(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Date(2026, 12, 2, 15, 0, 0, 0, time.Local)
	if err := s.RecordUsage("tab1", "deepseek-chat", 100, 50, 10, 20, now); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordUsage("tab1", "deepseek-chat", 30, 70, 5, 0, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordUsage("tab2", "glm-4.7", 200, 10, 0, 0, now); err != nil {
		t.Fatal(err)
	}
	sum, err := s.UsageSummary("2026-12-01", "2026-12-03")
	if err != nil {
		t.Fatal(err)
	}
	if len(sum) != 2 {
		t.Fatalf("want 2 rollup rows, got %d: %+v", len(sum), sum)
	}
	// deepseek-chat 聚合 130/120/15
	for _, d := range sum {
		if d.Model == "deepseek-chat" {
			if d.InputTokens != 130 || d.OutputTokens != 120 || d.ReasoningTokens != 15 {
				t.Fatalf("rollup wrong: %+v", d)
			}
		}
	}
	// 范围外不返回
	none, err := s.UsageSummary("2020-01-01", "2020-01-02")
	if err != nil || len(none) != 0 {
		t.Fatalf("empty range: %v %+v", err, none)
	}
	recs, err := s.UsageRecentRecords(10)
	if err != nil || len(recs) != 3 {
		t.Fatalf("records: %v %d", err, len(recs))
	}
}

func TestUsageCrossDayRollup(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	d1 := time.Date(2026, 12, 1, 23, 59, 0, 0, time.Local)
	d2 := time.Date(2026, 12, 2, 0, 1, 0, 0, time.Local)
	_ = s.RecordUsage("t", "m", 10, 0, 0, 0, d1)
	_ = s.RecordUsage("t", "m", 20, 0, 0, 0, d2)
	sum, _ := s.UsageSummary("2026-12-01", "2026-12-02")
	if len(sum) != 2 {
		t.Fatalf("cross day must split: %+v", sum)
	}
	if sum[0].Day != "2026-12-02" || sum[0].InputTokens != 20 {
		t.Fatalf("desc order: %+v", sum)
	}
}
