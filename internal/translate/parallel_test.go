package translate

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hj/nex-a-promax/internal/provider"
)

func TestGlossaryPrompt(t *testing.T) {
	p := glossaryPrompt(Glossary{"bug": "缺陷", "api": "接口"})
	if !strings.Contains(p, "bug => 缺陷") || !strings.Contains(p, "api => 接口") {
		t.Fatalf("glossary prompt wrong: %s", p)
	}
	if glossaryPrompt(nil) != "" {
		t.Fatal("nil glossary must render empty")
	}
}

func TestTranslateWithGlossary(t *testing.T) {
	var lastSys string
	inner := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := make([]byte, 4096)
		n, _ := r.Body.Read(body)
		lastSys = string(body[:n])
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"translated\"}}]}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer inner.Close()

	reg := provider.NewRegistry()
	reg.Upsert(provider.ProviderConfig{ID: "e2e", Wire: "openai-compat", BaseURL: inner.URL, Model: "m"})
	km := fakeKeys{}
	km.Set("e2e", "k")
	tr := NewTranslator(reg, km)

	out, err := tr.TranslateWithGlossary(context.Background(), "the bug", "中文", Glossary{"bug": "缺陷"})
	if err != nil {
		t.Fatal(err)
	}
	if out != "translated" {
		t.Fatalf("out = %s", out)
	}
	// 请求体是 JSON 序列化后的（> 转义为 \u003e），断言术语表关键内容存在
	if !strings.Contains(lastSys, "Glossary (MANDATORY translations)") || !strings.Contains(lastSys, "\u003c") && !strings.Contains(lastSys, "缺陷") {
		t.Fatalf("request missing glossary: %s", lastSys)
	}
}

func TestTranslateParallel(t *testing.T) {
	mk := func(reply string) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\""+reply+"\"}}]}\n\n")
			fmt.Fprint(w, "data: [DONE]\n\n")
		}))
	}
	s1, s2, s3 := mk("alpha"), mk("beta"), mk("boom")
	defer s1.Close()
	defer s2.Close()
	defer s3.Close()

	reg := provider.NewRegistry()
	reg.Upsert(provider.ProviderConfig{ID: "p1", Wire: "openai-compat", BaseURL: s1.URL, Model: "m"})
	reg.Upsert(provider.ProviderConfig{ID: "p2", Wire: "openai-compat", BaseURL: s2.URL, Model: "m"})
	reg.Upsert(provider.ProviderConfig{ID: "p3", Wire: "openai-compat", BaseURL: s3.URL, Model: "m"})
	km := fakeKeys{}
	km.Set("p1", "k")
	km.Set("p2", "k")
	// p3 故意不给 key → 并译里应出现失败结果
	tr := NewTranslator(reg, km)

	rs := tr.TranslateParallel(context.Background(), "hello", "中文", []string{"p1", "p2", "p3"}, nil)
	if len(rs) != 3 {
		t.Fatalf("results = %d, want 3", len(rs))
	}
	byID := map[string]ParallelResult{}
	for _, r := range rs {
		byID[r.ProviderID] = r
	}
	if byID["p1"].Text != "alpha" || byID["p2"].Text != "beta" {
		t.Fatalf("parallel texts wrong: %+v", rs)
	}
	if byID["p3"].Err == "" {
		t.Fatal("p3 must fail (no key)")
	}
	got, err := FirstSuccess(rs)
	if err != nil || (got != "alpha" && got != "beta") {
		t.Fatalf("FirstSuccess = %s, %v", got, err)
	}
}