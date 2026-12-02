package daily

import (
	"database/sql"
	"fmt"
	"time"
)

// ReportStore 日报存储（task 库）
type ReportStore struct {
	db *sql.DB
}

// NewReportStore 传入 store.Task 连接
func NewReportStore(db *sql.DB) *ReportStore {
	return &ReportStore{db: db}
}

// Report 一份日报
type Report struct {
	Day         string `json:"day"`
	Content     string `json:"content"`
	ItemCount   int    `json:"itemCount"`
	Sources     string `json:"sources"`
	GeneratedAt string `json:"generatedAt"`
}

// SaveReport UPSERT 按日（同日重跑覆盖）
func (s *ReportStore) SaveReport(day, content string, itemCount int, sources string) error {
	if day == "" {
		day = time.Now().Format("2006-01-02")
	}
	_, err := s.db.Exec(`INSERT INTO daily_reports(day, content, item_count, sources, generated_at)
		VALUES(?,?,?,?,datetime('now'))
		ON CONFLICT(day) DO UPDATE SET content=excluded.content, item_count=excluded.item_count,
		sources=excluded.sources, generated_at=datetime('now')`, day, content, itemCount, sources)
	return err
}

// GetReport 取某日日报
func (s *ReportStore) GetReport(day string) (*Report, error) {
	var r Report
	err := s.db.QueryRow("SELECT day, content, item_count, sources, generated_at FROM daily_reports WHERE day = ?", day).
		Scan(&r.Day, &r.Content, &r.ItemCount, &r.Sources, &r.GeneratedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no report for %s", day)
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// ListReports 最近 N 天列表（不含全文，内容截 200 预览）
func (s *ReportStore) ListReports(limit int) ([]Report, error) {
	if limit <= 0 {
		limit = 30
	}
	rows, err := s.db.Query("SELECT day, substr(content,1,200), item_count, sources, generated_at FROM daily_reports ORDER BY day DESC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Report
	for rows.Next() {
		var r Report
		if err := rows.Scan(&r.Day, &r.Content, &r.ItemCount, &r.Sources, &r.GeneratedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
