package daily

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// httpClient 共享
var httpClient = &http.Client{Timeout: 30 * time.Second}

// RSSSource RSS/Atom 订阅源（纯 Go 解析，兼容 RSS 2.0 与 Atom）
type RSSSource struct {
	SrcName string
	URL     string
}

// Name 源名
func (s *RSSSource) Name() string { return s.SrcName }

type rssFeed struct {
	Channel struct {
		Items []struct {
			Title       string    `xml:"title"`
			Links       []rssLink `xml:"link"`
			Description string    `xml:"description"`
			PubDate     rssTime   `xml:"pubDate"`
			Updated     rssTime   `xml:"updated"`
			Content     string    `xml:"content"`
		} `xml:"item"`
	} `xml:"channel"`
	Entries []struct {
		Title   string    `xml:"title"`
		Links   []rssLink `xml:"link"`
		Summary rssText   `xml:"summary"`
		Content rssText   `xml:"content"`
		Updated rssTime   `xml:"updated"`
	} `xml:"entry"`
}

type rssLink struct {
	Href string `xml:"href,attr"`
	Ch   string `xml:",chardata"`
}
type rssText struct {
	Ch string `xml:",chardata"`
}
type rssTime struct {
	Ch string `xml:",chardata"`
}

func (t rssTime) parse() time.Time {
	for _, layout := range []string{time.RFC1123Z, time.RFC1123, time.RFC822Z, time.RFC822, time.RFC3339, "2006-01-02T15:04:05Z07:00"} {
		if tt, err := time.Parse(layout, strings.TrimSpace(t.Ch)); err == nil {
			return tt
		}
	}
	return time.Time{}
}

// Fetch 拉取并解析
func (s *RSSSource) Fetch(ctx context.Context, since time.Time) ([]Item, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.URL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "nex-a-promax-daily/0.1")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("rss %s status %d", s.URL, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	var feed rssFeed
	if err := xml.Unmarshal(body, &feed); err != nil {
		return nil, fmt.Errorf("rss parse %s: %w", s.URL, err)
	}
	var out []Item
	for _, it := range feed.Channel.Items {
		at := it.PubDate.parse()
		if !since.IsZero() && !at.IsZero() && at.Before(since) {
			continue
		}
		link := ""
		for _, l := range it.Links {
			if l.Href != "" {
				link = l.Href
				break
			}
			if l.Ch != "" {
				link = l.Ch
			}
		}
		out = append(out, Item{
			Source: s.SrcName,
			Title:  cleanText(it.Title),
			URL:    link,
			Note:   clip(cleanText(it.Description), 160),
			At:     at,
		})
	}
	for _, en := range feed.Entries {
		at := en.Updated.parse()
		if !since.IsZero() && !at.IsZero() && at.Before(since) {
			continue
		}
		link := ""
		for _, l := range en.Links {
			if l.Href != "" {
				link = l.Href
				break
			}
		}
		out = append(out, Item{
			Source: s.SrcName,
			Title:  cleanText(en.Title),
			URL:    link,
			Note:   clip(cleanText(firstNonEmpty(en.Summary.Ch, en.Content.Ch)), 160),
			At:     at,
		})
	}
	return out, nil
}

// GitHubTrendingSource GitHub trending 页面抓取（HTML 正则提取仓库名+描述）
type GitHubTrendingSource struct {
	// Since 可选语言过滤，如 "go"、"rust"
	Language string
}

// Name 源名
func (s *GitHubTrendingSource) Name() string { return "github-trending" }

var (
	repoRe = regexp.MustCompile(`href="/([^"\s/]+/[^"\s/]+)/stargazers"`)
	descRe = regexp.MustCompile(`(?s)<p class="col-9[^"]*">\s*([^<]+?)\s*</p>`)
)

// Fetch 抓 trending 页（since 忽略：trending 本身就是当期）
func (s *GitHubTrendingSource) Fetch(ctx context.Context, since time.Time) ([]Item, error) {
	url := "https://github.com/trending"
	if s.Language != "" {
		url += "/" + s.Language
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; nex-a-promax)")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("trending status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	html := string(body)
	matches := repoRe.FindAllStringSubmatch(html, 25)
	descs := descRe.FindAllStringSubmatch(html, 40)
	var out []Item
	for i, m := range matches {
		if i >= 25 {
			break
		}
		note := ""
		if i < len(descs) {
			note = clip(strings.Join(strings.Fields(descs[i][1]), " "), 140)
		}
		out = append(out, Item{
			Source: "github-trending",
			Title:  m[1],
			URL:    "https://github.com/" + m[1],
			Note:   note,
			At:     time.Now(),
		})
	}
	return out, nil
}

// cleanText 折叠空白
func cleanText(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// clip 截断
func clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
