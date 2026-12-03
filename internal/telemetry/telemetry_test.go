package telemetry

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTelemetryCounter(t *testing.T) {
	path := filepath.Join(t.TempDir(), "telemetry.json")
	c := NewCounter(path)

	// 默认关：Count 丢弃
	if c.Enabled() {
		t.Fatal("want default disabled")
	}
	_ = c.Count("turn", "t1")
	if s := c.Snapshot(); s.Total != 0 {
		t.Fatalf("want 0 when disabled, got %d", s.Total)
	}

	// 开启后计数
	if err := c.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	_ = c.Count("turn", "t1")
	_ = c.Count("tool.run_command", "t1")
	_ = c.Count("turn", "t2")
	s := c.Snapshot()
	if s.Total != 3 || s.ByName["turn"] != 2 || s.ByName["tool.run_command"] != 1 {
		t.Fatalf("bad summary: %+v", s)
	}
	if len(s.ByDay) != 1 {
		t.Fatalf("want 1 day, got %d", len(s.ByDay))
	}

	// 持久化重载
	c2 := NewCounter(path)
	if !c2.Enabled() {
		t.Fatal("want enabled after reload")
	}
	if s2 := c2.Snapshot(); s2.Total != 3 {
		t.Fatalf("want 3 after reload, got %d", s2.Total)
	}

	// Reset 保留开关
	_ = c2.Reset()
	if !c2.Enabled() || c2.Snapshot().Total != 0 {
		t.Fatal("want enabled + zero after reset")
	}

	// 文件真实存在
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}
