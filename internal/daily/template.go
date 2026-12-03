package daily

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Template 日报模板包（F4.4）：允许用户自定义日报骨架。
// 全部字段可选——nil 字段回落内置默认渲染；{{date}} 占位符替换为 2006-01-02。
type Template struct {
	Header        *string `json:"header,omitempty"`        // 顶部整段（默认 "# Daily Report — {{date}}"）
	Empty         *string `json:"empty,omitempty"`        // 无条目提示行
	SectionFormat *string `json:"sectionFormat,omitempty"` // 分组标题格式，{{name}}/{{count}}
	ItemFormat    *string `json:"itemFormat,omitempty"`    // 条目行格式，{{title}}/{{url}}/{{note}}
	Footer        *string `json:"footer,omitempty"`        // 尾部整段
}


// LoadTemplate 从 dir/templates/daily-template.json 读模板；不存在返回 nil,nil
func LoadTemplate(dataDir string) (*Template, error) {
	p := filepath.Join(dataDir, "templates", "daily-template.json")
	b, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var t Template
	if err := json.Unmarshal(b, &t); err != nil {
		return nil, fmt.Errorf("daily template: %w", err)
	}
	return &t, nil
}

// SaveTemplate 原子写模板（tmp+rename）
func SaveTemplate(dataDir string, t *Template) error {
	dir := filepath.Join(dataDir, "templates")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return err
	}
	p := filepath.Join(dir, "daily-template.json")
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

// RenderWith 按模板渲染（t 为 nil 时等价 Render）
func RenderWith(t *Template, date time.Time, items []Item, errs []string) string {
	if t == nil {
		return Render(date, items, errs)
	}
	ds := date.Format("2006-01-02")
	var b strings.Builder
	header := "# Daily Report — {{date}}"
	if t.Header != nil {
		header = *t.Header
	}
	b.WriteString(strings.ReplaceAll(header, "{{date}}", ds) + "\n\n")
	if len(items) == 0 {
		empty := "_No items collected._"
		if t.Empty != nil {
			empty = *t.Empty
		}
		b.WriteString(empty + "\n\n")
	}
	sectionFmt := "## {{name}} ({{count}})"
	if t.SectionFormat != nil {
		sectionFmt = *t.SectionFormat
	}
	itemFmt := "- {{title}}{{url}}{{note}}"
	if t.ItemFormat != nil {
		itemFmt = *t.ItemFormat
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
		sec := strings.ReplaceAll(sectionFmt, "{{name}}", src)
		sec = strings.ReplaceAll(sec, "{{count}}", fmt.Sprintf("%d", len(bySrc[src])))
		b.WriteString(sec + "\n\n")
		for _, it := range bySrc[src] {
			// 默认 itemFmt 需要分隔符前缀；自定义格式原样替换（作者自己控制分隔符）
			urlVal, noteVal := it.URL, it.Note
			if itemFmt == "- {{title}}{{url}}{{note}}" {
				urlVal, noteVal = urlPart(it.URL), notePart(it.Note)
			}
			line := strings.ReplaceAll(itemFmt, "{{title}}", it.Title)
			line = strings.ReplaceAll(line, "{{url}}", urlVal)
			line = strings.ReplaceAll(line, "{{note}}", noteVal)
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
	if t.Footer != nil {
		b.WriteString(strings.ReplaceAll(*t.Footer, "{{date}}", ds) + "\n")
	}
	return b.String()
}

func urlPart(u string) string {
	if u == "" {
		return ""
	}
	return " — " + u
}

func notePart(n string) string {
	if n == "" {
		return ""
	}
	return "\n  " + n
}