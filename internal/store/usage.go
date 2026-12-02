package store

import (
	"database/sql"
	"fmt"
	"time"
)

// UsageRecord 一次模型调用的用量明细
type UsageRecord struct {
	RecordID        string `json:"recordId"`
	TabID           string `json:"tabId"`
	Model           string `json:"model"`
	InputTokens     int64  `json:"inputTokens"`
	OutputTokens    int64  `json:"outputTokens"`
	ReasoningTokens int64  `json:"reasoningTokens"`
	CachedTokens    int64  `json:"cachedTokens"`
	RecordedAt      string `json:"recordedAt"`
}

// RecordUsage 落一条明细 + UPSERT 当日 rollup（本地日期）。事务保证两表一致。
func (s *Store) RecordUsage(tabID, model string, input, output, reasoning, cached int64, now time.Time) error {
	day := now.Format("2006-01-02")
	tx, err := s.Usage.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()
	_, err = tx.Exec(
		"INSERT INTO usage_records (record_id, tab_id, model, input_tokens, output_tokens, reasoning_tokens, cached_tokens, recorded_at) VALUES (?,?,?,?,?,?,?,?)",
		fmt.Sprintf("u_%d_%s", now.UnixNano(), tabID), tabID, model, input, output, reasoning, cached,
		now.UTC().Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("insert record: %w", err)
	}
	_, err = tx.Exec(
		"INSERT INTO usage_rollups (day, model, input_tokens, output_tokens, reasoning_tokens) VALUES (?,?,?,?,?) "+
			"ON CONFLICT(day, model) DO UPDATE SET input_tokens=input_tokens+excluded.input_tokens, "+
			"output_tokens=output_tokens+excluded.output_tokens, reasoning_tokens=reasoning_tokens+excluded.reasoning_tokens",
		day, model, input, output, reasoning)
	if err != nil {
		return fmt.Errorf("upsert rollup: %w", err)
	}
	return tx.Commit()
}

// UsageDay 按日按模型聚合行
type UsageDay struct {
	Day             string `json:"day"`
	Model           string `json:"model"`
	InputTokens     int64  `json:"inputTokens"`
	OutputTokens    int64  `json:"outputTokens"`
	ReasoningTokens int64  `json:"reasoningTokens"`
}

// UsageSummary 读取 [fromDay, toDay] 的 rollup（含边界），day 格式 2006-01-02
func (s *Store) UsageSummary(fromDay, toDay string) ([]UsageDay, error) {
	rows, err := s.Usage.Query(
		"SELECT day, model, input_tokens, output_tokens, reasoning_tokens FROM usage_rollups "+
			"WHERE day >= ? AND day <= ? ORDER BY day DESC, model", fromDay, toDay)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []UsageDay{}
	for rows.Next() {
		var d UsageDay
		if err := rows.Scan(&d.Day, &d.Model, &d.InputTokens, &d.OutputTokens, &d.ReasoningTokens); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// UsageRecentRecords 最近 N 条明细（调试/前端展示）
func (s *Store) UsageRecentRecords(limit int) ([]UsageRecord, error) {
	rows, err := s.Usage.Query(
		"SELECT record_id, COALESCE(tab_id,''), model, input_tokens, output_tokens, reasoning_tokens, cached_tokens, recorded_at "+
			"FROM usage_records ORDER BY recorded_at DESC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []UsageRecord{}
	for rows.Next() {
		var r UsageRecord
		if err := rows.Scan(&r.RecordID, &r.TabID, &r.Model, &r.InputTokens, &r.OutputTokens, &r.ReasoningTokens, &r.CachedTokens, &r.RecordedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

var _ = sql.ErrNoRows // keep import if unused later
