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

// fakeKeys 内存 KeyStore
type fakeKeys map[string]string

func (f fakeKeys) Set(providerID, apiKey string) error { f[providerID] = apiKey; return nil }
func (f fakeKeys) Get(providerID string) (string, error) {
	if v, ok := f[providerID]; ok {
		return v, nil
	}
	return "", fmt.Errorf("no key for provider: %s", providerID)
}
func (f fakeKeys) Delete(providerID string) error { delete(f, providerID); return nil }

// scriptedSSE 假 openai-compat 服务器（照 provider 测试的方式）
func TestTranslateViaSSE(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"id\":\"1\",\"choices\":[{\"delta\":{\"content\":\"Hello\"}}]}\n\n"))
		_, _ = w.Write([]byte("data: {\"id\":\"1\",\"choices\":[{\"delta\":{\"content\":\" world\"}}]}\n\n"))
		_, _ = w.Write([]byte("data: [DONE]\n\n"))
	}))
	defer srv.Close()

	reg := provider.NewRegistry()
	reg.Register(provider.ProviderConfig{ID: "test", Name: "Test", Wire: provider.WireOpenAICompat, BaseURL: srv.URL, Model: "m"})
	keys := fakeKeys{"test": "sk-test"}

	tr := NewTranslator(reg, keys)
	out, err := tr.Translate(context.Background(), "你好世界", "English")
	if err != nil {
		t.Fatal(err)
	}
	if out != "Hello world" {
		t.Fatalf("out: %q", out)
	}
}

func TestTranslateErrors(t *testing.T) {
	tr := NewTranslator(nil, nil)
	if _, err := tr.Translate(context.Background(), "x", "en"); err == nil {
		t.Fatal("want error for nil config")
	}
	// 空 provider
	reg := provider.NewRegistry()
	tr2 := NewTranslator(reg, fakeKeys{})
	if _, err := tr2.Translate(context.Background(), "x", "en"); err == nil {
		t.Fatal("want error for no provider")
	}
}
