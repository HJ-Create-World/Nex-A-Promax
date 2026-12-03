package daily

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// HNSource Hacker News 官方 API（纯 JSON）。Kind: "top" | "best" | "ask" | "show"
type HNSource struct {
	SrcName string
	Kind    string // top/best
	Limit   int    // 默认 10
}

func (s *HNSource) Name() string { return s.SrcName }

type hnItem struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	Score       int    `json:"score"`
	By          string `json:"by"`
	Time        int64  `json:"time"`
	Text        string `json:"text"`
	Descendants int    `json:"descendants"`
}

// Fetch 拉取 HN 条目（since 过滤：仅保留 since 之后的新条目，避免日报混入旧文）
func (s *HNSource) Fetch(ctx context.Context, since time.Time) ([]Item, error) {
	kind := s.Kind
	if kind == "" {
		kind = "top"
	}
	limit := s.Limit
	if limit <= 0 {
		limit = 10
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://hacker-news.firebaseio.com/v0/"+kind+"stories.json", nil)
	if err != nil {
		return nil, err
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("hn api status %d", resp.StatusCode)
	}
	var ids []int
	if err := json.NewDecoder(resp.Body).Decode(&ids); err != nil {
		return nil, err
	}
	if len(ids) > limit*3 {
		ids = ids[:limit*3]
	}
	var out []Item
	for _, id := range ids {
		if len(out) >= limit {
			break
		}
		item, err := s.fetchItem(ctx, id)
		if err != nil {
			continue // 单条失败不拖垮整源
		}
		ts := time.Unix(item.Time, 0)
		if ts.Before(since) {
			continue
		}
		link := item.URL
		if link == "" {
			link = fmt.Sprintf("https://news.ycombinator.com/item?id=%d", item.ID)
		}
		desc := strings.TrimSpace(item.Text)
		if len(desc) > 200 {
			desc = desc[:200] + "…"
		}
		out = append(out, Item{
			Source: s.SrcName,
			Title:  item.Title,
			URL:    link,
			Note:   fmt.Sprintf("%d pts · %d comments", item.Score, item.Descendants) + noteSuffix(desc),
			At:     ts,
		})
	}
	return out, nil
}

func (s *HNSource) fetchItem(ctx context.Context, id int) (*hnItem, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		fmt.Sprintf("https://hacker-news.firebaseio.com/v0/item/%d.json", id), nil)
	if err != nil {
		return nil, err
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("hn item status %d", resp.StatusCode)
	}
	var it hnItem
	if err := json.NewDecoder(resp.Body).Decode(&it); err != nil {
		return nil, err
	}
	return &it, nil
}

// noteSuffix 摘要拼接到 pts 之后
func noteSuffix(desc string) string {
	if desc == "" {
		return ""
	}
	return " — " + desc
}

// BuiltinDefaults 内置默认源清单（PRD F4.2 MVP 10 源）：
// GitHub Trending(go) + HN top/best + Go Blog + Lobsters + arXiv cs.AI +
// IEEE Spectrum + V2EX hot + InfoQ CN + Product Hunt。
// 用户自定义源在 app 层追加（sourcefile）。 Disabled 内置源跳过注册。
func BuiltinDefaults() []Source {
	return []Source{
		&GitHubTrendingSource{Language: "go"},
		&HNSource{SrcName: "hacker-news-top", Kind: "top"},
		&HNSource{SrcName: "hacker-news-best", Kind: "best"},
		&RSSSource{SrcName: "go-blog", URL: "https://go.dev/blog/feed.atom"},
		&RSSSource{SrcName: "lobsters", URL: "https://lobste.rs/rss"},
		&RSSSource{SrcName: "arxiv-cs-ai", URL: "http://export.arxiv.org/rss/cs.AI"},
		&RSSSource{SrcName: "ieee-spectrum", URL: "https://spectrum.ieee.org/feeds/topic/robotics.rss"},
		&RSSSource{SrcName: "v2ex-hot", URL: "https://www.v2ex.com/index.xml"},
		&RSSSource{SrcName: "infoq-cn", URL: "https://www.infoq.cn/feed"},
		&RSSSource{SrcName: "product-hunt", URL: "https://www.producthunt.com/feed"},
	}
}