// Package search 跨会话全局搜索：扫 sessions/*.jsonl 的消息文本。
package search

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/hj/nex-a-promax/internal/agent"
)

// Hit 单条命中
type Hit struct {
	TabID    string `json:"tabId"`
	Role     string `json:"role"`
	Snippet  string `json:"snippet"`
	At       time.Time `json:"at"`
}

// Result 按 tab 分组的搜索结果
type Result struct {
	Query string `json:"query"`
	Total int      `json:"total"`
	Groups map[string][]Hit `json:"groups"`
}

// linePayload 取会话行 payload（HMAC 行格式 <payload>\t<hex mac>；legacy 行整行即 payload）
func linePayload(line string) string {
	if i := strings.LastIndexByte(line, '\t'); i >= 0 {
		return line[:i]
	}
	return line
}

// Search 关键词搜索（大小写不敏感，snippet 上下文 ±60 字符）。
// maxPerTab 每会话最多命中数（防单 tab 刷屏），maxTabs 最多扫到的 tab 数。
func Search(dataDir, query string, maxPerTab, maxTabs int) (*Result, error) {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return nil, fmt.Errorf("empty query")
	}
	files, err := filepath.Glob(filepath.Join(dataDir, "sessions", "session_*.jsonl"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files) // 稳定顺序
	res := &Result{Query: query, Groups: map[string][]Hit{}}
	scanned := 0
	for _, f := range files {
		if scanned >= maxTabs {
			break
		}
		tab := tabIDOf(f)
		if tab == "" {
			continue
		}
		per := 0
		fh, err := os.Open(f)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(fh)
		sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" {
				continue
			}
			var m agent.Message
			if err := json.Unmarshal([]byte(linePayload(line)), &m); err != nil {
				continue // 坏行跳过（防篡改/半写）
			}
			if !strings.Contains(strings.ToLower(m.Content), q) {
				continue
			}
			res.Groups[tab] = append(res.Groups[tab], Hit{
				TabID: tab, Role: string(m.Role),
				Snippet: snippetOf(m.Content, q, 60),
				At: m.CreatedAt,
			})
			per++
			res.Total++
			if per >= maxPerTab {
				break
			}
		}
		fh.Close()
		if per > 0 {
			scanned++
		}
	}
	return res, nil
}

// tabIDOf 从文件名取 tabID（session_<tab>.jsonl → <tab>）
func tabIDOf(path string) string {
	b := filepath.Base(path)
	if !strings.HasPrefix(b, "session_") || !strings.HasSuffix(b, ".jsonl") {
		return ""
	}
	return strings.TrimSuffix(strings.TrimPrefix(b, "session_"), ".jsonl")
}

// snippetOf 命中点上下文
func snippetOf(content, q string, ctx int) string {
	lower := strings.ToLower(content)
	i := strings.Index(lower, q)
	if i < 0 {
		return ""
	}
	lo := i - ctx
	if lo < 0 { lo = 0 }
	hi := i + len(q) + ctx
	if hi > len(content) { hi = len(content) }
	s := content[lo:hi]
	if lo > 0 { s = "…" + s }
	if hi < len(content) { s += "…" }
	return s
}
