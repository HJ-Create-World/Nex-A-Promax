package daily

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"
)

// ExportHTML 把日报 markdown 渲染成独立 HTML 文件（浏览器打开可另存/打印为 PDF）。
// 返回写出路径。零外部依赖；CJK 原样输出（meta charset=utf-8）。
func ExportHTML(r *Report, dir string) (string, error) {
	if r == nil {
		return "", fmt.Errorf("nil report")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	p := filepath.Join(dir, "daily-"+r.Day+".html")
	var b strings.Builder
	b.WriteString("<!DOCTYPE html><html><head><meta charset=\"utf-8\"><title>Nex-A Daily ")
	b.WriteString(html.EscapeString(r.Day))
	b.WriteString("</title><style>body{font-family:Segoe UI,sans-serif;max-width:820px;margin:40px auto;color:#222;line-height:1.6}h1{border-bottom:2px solid #4A90D9;padding-bottom:8px}h2{color:#4A90D9;margin-top:28px}li{margin:4px 0}footer{color:#888;font-size:12px;margin-top:40px;border-top:1px solid #ddd;padding-top:8px}</style></head><body>")
	b.WriteString("<h1>Nex-A Daily — " + html.EscapeString(r.Day) + "</h1>")
	for _, line := range strings.Split(r.Content, "\n") {
		line = strings.TrimRight(line, "\r")
		switch {
		case strings.HasPrefix(line, "## "):
			b.WriteString("<h2>" + html.EscapeString(strings.TrimPrefix(line, "## ")) + "</h2>")
		case strings.HasPrefix(line, "# "):
			b.WriteString("<h2>" + html.EscapeString(strings.TrimPrefix(line, "# ")) + "</h2>")
		case strings.HasPrefix(line, "- "):
			b.WriteString("<li>" + html.EscapeString(strings.TrimPrefix(line, "- ")) + "</li>")
		case line == "":
			// 空行跳过
		default:
			b.WriteString("<p>" + html.EscapeString(line) + "</p>")
		}
	}
	b.WriteString("<footer>Generated " + html.EscapeString(r.GeneratedAt) + " · " +
		fmt.Sprintf("%d items · sources: %s", r.ItemCount, html.EscapeString(r.Sources)) +
		" · Nex-A-Promax</footer></body></html>")
	if err := os.WriteFile(p, []byte(b.String()), 0o644); err != nil {
		return "", err
	}
	return p, nil
}
