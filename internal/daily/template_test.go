package daily

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRenderWithTemplate(t *testing.T) {
	h := "# 我的一天 {{date}}\n由 Nex-A 生成"
	sec := "### {{name}} · {{count}} 条"
	item := "* {{title}} <{{url}}>"
	foot := "祝好，{{date}}"
	tr := Template{Header: &h, SectionFormat: &sec, ItemFormat: &item, Footer: &foot}
	date := time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)
	items := []Item{
		{Source: "hn", Title: "Go 1.27", URL: "https://go.dev", Note: "88 pts"},
		{Source: "hn", Title: "NoURL item"},
	}
	out := RenderWith(&tr, date, items, nil)
	if !strings.Contains(out, "# 我的一天 2026-12-03") {
		t.Fatalf("header template not applied:\n%s", out)
	}
	if !strings.Contains(out, "### hn · 2 条") {
		t.Fatalf("section template not applied:\n%s", out)
	}
	if !strings.Contains(out, "* Go 1.27 <https://go.dev>") {
		t.Fatalf("item template not applied:\n%s", out)
	}
	// 无 URL 条目：{{url}} 原样替换为空（模板作者自己控制分隔符）
	if !strings.Contains(out, "* NoURL item <>") {
		t.Fatalf("empty url should substitute empty:%s", out)
	}
	if !strings.Contains(out, "祝好，2026-12-03") {
		t.Fatalf("footer not applied:\n%s", out)
	}
}

func TestTemplateRoundTrip(t *testing.T) {
	dataDir := t.TempDir()
	// 未配置 → nil, nil
	got, err := LoadTemplate(dataDir)
	if err != nil || got != nil {
		t.Fatalf("no template should return nil,nil; got %v, %v", got, err)
	}
	h := "H {{date}}"
	if err := SaveTemplate(dataDir, &Template{Header: &h}); err != nil {
		t.Fatal(err)
	}
	got, err = LoadTemplate(dataDir)
	if err != nil || got == nil || got.Header == nil || *got.Header != "H {{date}}" {
		t.Fatalf("round trip broken: %v %v %+v", err, got, got)
	}
	// 坏 JSON 报错
	p := filepath.Join(dataDir, "templates", "daily-template.json")
	if err := os.WriteFile(p, []byte("{bad"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadTemplate(dataDir); err == nil {
		t.Fatal("bad json should error")
	}
}