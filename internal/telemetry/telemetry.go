// Package telemetry 纯本地用量计数（privacy-first：默认关闭、不联网上报、只写本地 JSON，供用户自查/自愿导出）。
package telemetry

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Event 一次计数事件
type Event struct {
	Name string `json:"name"`
	At   int64  `json:"at"`
	Tab  string `json:"tab,omitempty"`
}

type counterData struct {
	Enabled bool             `json:"enabled"`
	Total   int64            `json:"total"`
	ByName  map[string]int64 `json:"byName"`
	ByDay   map[string]int64 `json:"byDay"`
	Recent  []Event          `json:"recent"`
}

// Counter 本地计数器（mu + 全量重写，量小无所谓）
type Counter struct {
	path   string
	mu     sync.Mutex
	data   counterData
	loaded bool
}

func NewCounter(path string) *Counter {
	return &Counter{path: path, data: counterData{ByName: map[string]int64{}, ByDay: map[string]int64{}}}
}

func (c *Counter) loadLocked() {
	if c.loaded {
		return
	}
	c.loaded = true
	b, err := os.ReadFile(c.path)
	if err != nil {
		return
	}
	var d counterData
	if json.Unmarshal(b, &d) == nil {
		if d.ByName == nil {
			d.ByName = map[string]int64{}
		}
		if d.ByDay == nil {
			d.ByDay = map[string]int64{}
		}
		c.data = d
	}
}

func (c *Counter) saveLocked() error {
	if err := os.MkdirAll(filepath.Dir(c.path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c.data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(c.path, b, 0o644)
}

func (c *Counter) SetEnabled(on bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.loadLocked()
	c.data.Enabled = on
	return c.saveLocked()
}

func (c *Counter) Enabled() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.loadLocked()
	return c.data.Enabled
}

// Count 记一次事件（未启用时静默丢弃）
func (c *Counter) Count(name, tabID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.loadLocked()
	if !c.data.Enabled {
		return nil
	}
	c.data.Total++
	c.data.ByName[name]++
	day := time.Now().Format("2006-01-02")
	c.data.ByDay[day]++
	c.data.Recent = append(c.data.Recent, Event{Name: name, At: time.Now().Unix(), Tab: tabID})
	if len(c.data.Recent) > 200 {
		c.data.Recent = c.data.Recent[len(c.data.Recent)-200:]
	}
	return c.saveLocked()
}

type Summary struct {
	Enabled bool             `json:"enabled"`
	Total   int64            `json:"total"`
	ByName  map[string]int64 `json:"byName"`
	ByDay   map[string]int64 `json:"byDay"`
	Recent  []Event          `json:"recent"`
}


func (c *Counter) Snapshot() Summary {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.loadLocked()
	s := Summary{Enabled: c.data.Enabled, Total: c.data.Total, ByName: map[string]int64{}, ByDay: map[string]int64{}}
	for k, v := range c.data.ByName {
		s.ByName[k] = v
	}
	for k, v := range c.data.ByDay {
		s.ByDay[k] = v
	}
	return s
}

// Reset 清空统计（保留开关状态）
func (c *Counter) Reset() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.loadLocked()
	on := c.data.Enabled
	c.data = counterData{Enabled: on, ByName: map[string]int64{}, ByDay: map[string]int64{}}
	return c.saveLocked()
}

// ExportCSV 导出统计为 CSV（两个段：daily 汇总 + name 计数），返回写入行数。
// UTF-8 无 BOM；调用方负责路径（约定 dataDir/telemetry-export.csv）。
func (c *Counter) ExportCSV(path string) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.loadLocked()
	days := make([]string, 0, len(c.data.ByDay))
	for d := range c.data.ByDay {
		days = append(days, d)
	}
	sort.Strings(days)
	names := make([]string, 0, len(c.data.ByName))
	for n := range c.data.ByName {
		names = append(names, n)
	}
	sort.Strings(names)
	var b strings.Builder
	b.WriteString("section,key,count\r\n")
	rows := 0
	for _, d := range days {
		b.WriteString("daily,")
		b.WriteString(csvField(d))
		b.WriteString(",")
		b.WriteString(strconv.FormatInt(c.data.ByDay[d], 10))
		b.WriteString("\r\n")
		rows++
	}
	for _, n := range names {
		b.WriteString("name,")
		b.WriteString(csvField(n))
		b.WriteString(",")
		b.WriteString(strconv.FormatInt(c.data.ByName[n], 10))
		b.WriteString("\r\n")
		rows++
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return 0, err
	}
	return rows, os.WriteFile(path, []byte(b.String()), 0o644)
}

// csvField 简易 CSV 字段转义（含逗号/引号/换行时加引号）
func csvField(s string) string {
	if strings.ContainsAny(s, ",\"\r\n") {
		return "\"" + strings.ReplaceAll(s, "\"", "\"\"") + "\""
	}
	return s
}
