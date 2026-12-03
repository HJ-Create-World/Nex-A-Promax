package daily

import (
	"context"
	"strings"
	"time"
)

// DailyJob 心跳跑批：collect → render → save 当日日报
type DailyJob struct {
	Engine *Engine
	Store  *ReportStore
	// Template 日报模板包（F4.4；nil = 内置默认渲染）
	Template *Template
	// Clock 时间函数（测试注入）
	Clock func() time.Time
}

// Name 任务名
func (j *DailyJob) Name() string { return "daily-report" }

// Interval 每小时跑一次（重跑覆盖当日）
func (j *DailyJob) Interval() time.Duration { return time.Hour }

// Run 跑批
func (j *DailyJob) Run(ctx context.Context) error {
	now := time.Now
	if j.Clock != nil {
		now = j.Clock
	}
	day := now()
	items, errs := j.Engine.Collect(ctx, day.AddDate(0, 0, -1))
	md := RenderWith(j.Template, day, items, errs)
	srcs := make([]string, 0)
	seen := map[string]bool{}
	for _, it := range items {
		if !seen[it.Source] {
			seen[it.Source] = true
			srcs = append(srcs, it.Source)
		}
	}
	return j.Store.SaveReport(day.Format("2006-01-02"), md, len(items), strings.Join(srcs, ","))
}
