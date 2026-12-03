package daily

import (
	"strconv"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// jsonInt int64 → JSON 数字字面量
func jsonInt(v int64) string { return strconv.FormatInt(v, 10) }

// hnBase 用 httptest 假 HN API 替换源 URL 的辅助——HNSource 的 URL 是常量，
// 测试通过替换 httpClient Transport 重定向到测试服务器。
type hnRedirect struct {
	base string
	next http.RoundTripper
}

func (h hnRedirect) RoundTrip(req *http.Request) (*http.Response, error) {
	if strings.Contains(req.URL.Host, "hacker-news.firebaseio.com") {
		req.URL.Scheme = "http"
		req.URL.Host = h.base
	}
	return h.next.RoundTrip(req)
}

func TestHNSourceFetch(t *testing.T) {
	now := time.Now()
	mux := http.NewServeMux()
	mux.HandleFunc("/v0/topstories.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte("[101,102,103,201]")) // 201 是旧条目，应被 since 过滤
	})
	mux.HandleFunc("/v0/item/101.json", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"id":101,"title":"Go 1.27 released","url":"https://go.dev","score":420,"by":"gopher","time":` + jsonInt(now.Add(-1*time.Hour).Unix()) + `,"descendants":33}`))
	})
	mux.HandleFunc("/v0/item/102.json", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"id":102,"title":"Ask HN: favorite terminal?","score":88,"by":"t","time":` + jsonInt(now.Add(-2*time.Hour).Unix()) + `,"descendants":14}`))
	})
	mux.HandleFunc("/v0/item/103.json", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"id":103,"title":"Show HN: my side project","url":"https://example.com","score":12,"by":"x","time":` + jsonInt(now.Add(-3*time.Hour).Unix()) + `,"descendants":2}`))
	})
	mux.HandleFunc("/v0/item/201.json", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"id":201,"title":"old item","score":1,"time":` + jsonInt(now.Add(-48*time.Hour).Unix()) + `}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	oldT := httpClient
	httpClient = &http.Client{Timeout: 5 * time.Second, Transport: hnRedirect{base: srv.URL[7:], next: http.DefaultTransport}}
	defer func() { httpClient = oldT }()

	s := &HNSource{SrcName: "hn-top", Kind: "top", Limit: 10}
	items, err := s.Fetch(context.Background(), now.Add(-24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 {
		t.Fatalf("items = %d, want 3 (old filtered)", len(items))
	}
	if items[0].Title != "Go 1.27 released" || items[0].URL != "https://go.dev" {
		t.Fatalf("first item wrong: %+v", items[0])
	}
	if !strings.Contains(items[1].Note, "88 pts") {
		t.Fatalf("note missing score: %s", items[1].Note)
	}
	// 无 URL 的 Ask HN 回链到 item 页
	if !strings.Contains(items[1].URL, "news.ycombinator.com/item?id=102") {
		t.Fatalf("ask-hn backlink wrong: %s", items[1].URL)
	}
}

func TestBuiltinDefaults(t *testing.T) {
	all := BuiltinDefaults()
	if len(all) != 10 {
		t.Fatalf("builtin sources = %d, want 10", len(all))
	}
	names := map[string]bool{}
	for _, s := range all {
		names[s.Name()] = true
	}
	for _, want := range []string{"hacker-news-top", "go-blog", "arxiv-cs-ai", "v2ex-hot", "product-hunt"} {
		if !names[want] {
			t.Fatalf("missing builtin source: %s (have %v)", want, names)
		}
	}
}