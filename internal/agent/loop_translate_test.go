package agent

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hj/nex-a-promax/internal/provider"
	"github.com/hj/nex-a-promax/internal/translate"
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

func TestLoopTranslateTool(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"BONJOUR\"}}]}\n\n"))
		_, _ = w.Write([]byte("data: [DONE]\n\n"))
	}))
	defer srv.Close()

	reg := provider.NewRegistry()
	reg.Register(provider.ProviderConfig{ID: "test", Name: "Test", Wire: provider.WireOpenAICompat, BaseURL: srv.URL, Model: "m"})
	l := &Loop{tools: fakeExec{}, TT: translate.NewTranslator(reg, fakeKeys{"test": "k"})}

	// defs 里有 translate_text
	found := false
	for _, d := range l.mergedToolDefs() {
		if d.Name == "translate_text" {
			found = true
		}
	}
	if !found {
		t.Fatal("translate_text not in defs")
	}

	out, err := l.routeExecute(context.Background(), "t", "translate_text", `{"text":"bonjour","target_lang":"English"}`)
	if err != nil {
		t.Fatal(err)
	}
	if out != "BONJOUR" {
		t.Fatalf("out: %q", out)
	}

	// nil TT
	l2 := &Loop{tools: fakeExec{}}
	out2, err := l2.routeExecute(context.Background(), "t", "translate_text", `{"text":"x"}`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out2, "not configured") {
		t.Fatalf("nil TT: %s", out2)
	}

	// 空文本报错
	if _, err := l.routeExecute(context.Background(), "t", "translate_text", `{"text":""}`); err == nil {
		t.Fatal("want error for empty text")
	}
}
