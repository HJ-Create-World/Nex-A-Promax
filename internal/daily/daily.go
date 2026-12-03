// Package daily 日报引擎：源适配器框架 + 聚合渲染 + 本地落库 + 心跳跑批。
// 设计（M3-W2）：Source 接口拉取条目；Report 按日期聚合渲染 markdown；
// 存 task 库 daily_reports；自学习 = 记录用户对条目的采纳/忽略反馈，调整源权重。
package daily

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Item 一条源内容
type Item struct {
	Source string // 源名（如 github / rss）
	Title  string
	URL    string
	Note   string // 摘要/备注
	At     time.Time
}

// Source 日报源适配器接口（扩展点：实现即可接入）
type Source interface {
	Name() string
	Fetch(ctx context.Context, since time.Time) ([]Item, error)
}

// Feedback 用户对条目的反馈（自学习输入）
type Feedback int

const (
	FeedbackNone    Feedback = 0
	FeedbackAdopted Feedback = 1  // 采纳（写进日报/置顶）
	FeedbackIgnored Feedback = -1 // 忽略
)

// Engine 日报引擎
type Engine struct {
	sources []Source
	// weights 源权重（自学习：采纳 +0.1 上限 2.0；忽略 -0.1 下限 0.1）
	weights map[string]float64
}

// NewEngine sources 顺序即渲染顺序基础
func NewEngine(sources ...Source) *Engine {
	e := &Engine{weights: map[string]float64{}}
	for _, s := range sources {
		e.weights[s.Name()] = 1.0
	}
	e.sources = sources
	return e
}

// AddSource 动态注册源（自学习源管理）
func (e *Engine) AddSource(s Source) {
	e.sources = append(e.sources, s)
	if e.weights == nil {
		e.weights = map[string]float64{}
	}
	if _, ok := e.weights[s.Name()]; !ok {
		e.weights[s.Name()] = 1.0
	}
}

// Learn 反馈自学习
func (e *Engine) Learn(src string, fb Feedback) {
	w, ok := e.weights[src]
	if !ok {
		w = 1.0
	}
	switch fb {
	case FeedbackAdopted:
		w += 0.1
	case FeedbackIgnored:
		w -= 0.1
	}
	if w < 0.1 {
		w = 0.1
	}
	if w > 2.0 {
		w = 2.0
	}
	e.weights[src] = w
}

// Weight 查询源权重
func (e *Engine) Weight(src string) float64 { return e.weights[src] }

// Collect 拉全部源（单源失败不中断，错误记进条目流）
func (e *Engine) Collect(ctx context.Context, since time.Time) ([]Item, []string) {
	var items []Item
	var errs []string
	for _, s := range e.sources {
		its, err := s.Fetch(ctx, since)
		if err != nil {
			errs = append(errs, s.Name()+": "+err.Error())
			continue
		}
		items = append(items, its...)
	}
	// 权重排序：高权重源在前，同权重按时间倒序
	sort.SliceStable(items, func(i, j int) bool {
		wi, wj := e.weights[items[i].Source], e.weights[items[j].Source]
		if wi != wj {
			return wi > wj
		}
		return items[i].At.After(items[j].At)
	})
	return items, errs
}

// Render 聚合渲染 markdown 日报
func Render(date time.Time, items []Item, errs []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Daily Report — %s\n\n", date.Format("2006-01-02"))
	if len(items) == 0 {
		b.WriteString("_No items collected._\n\n")
	}
	bySrc := map[string][]Item{}
	var order []string
	for _, it := range items {
		if _, ok := bySrc[it.Source]; !ok {
			order = append(order, it.Source)
		}
		bySrc[it.Source] = append(bySrc[it.Source], it)
	}
	for _, src := range order {
		fmt.Fprintf(&b, "## %s (%d)\n\n", src, len(bySrc[src]))
		for _, it := range bySrc[src] {
			line := "- " + it.Title
			if it.URL != "" {
				line += " — " + it.URL
			}
			if it.Note != "" {
				line += "\n  " + it.Note
			}
			b.WriteString(line + "\n")
		}
		b.WriteString("\n")
	}
	if len(errs) > 0 {
		b.WriteString("## Errors\n\n")
		for _, e := range errs {
			b.WriteString("- " + e + "\n")
		}
		b.WriteString("\n")
	}
	return b.String()
}
