package agent

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hj/nex-a-promax/internal/provider"
)

func TestRunSubagent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"sub done\"}}]}\n\n"))
		_, _ = w.Write([]byte("data: [DONE]\n\n"))
	}))
	defer srv.Close()

	reg := provider.NewRegistry()
	reg.Register(provider.ProviderConfig{ID: "test", Name: "Test", Wire: provider.WireOpenAICompat, BaseURL: srv.URL, Model: "m"})
	l := &Loop{tools: fakeExec{}, keys: fakeKeys{"test": "k"}, cancels: map[string]context.CancelFunc{}}
	l.registry = reg

	dataDir := t.TempDir()
	res, err := l.RunSubagent(context.Background(), dataDir, "parent", SubagentDef{Name: "researcher", Prompt: "Be concise."}, "summarize x")
	if err != nil { t.Fatal(err) }
	if !strings.HasPrefix(res.TabID, "sub-researcher-") { t.Fatalf("tab: %q", res.TabID) }
	if len(res.Replies) == 0 || res.Replies[len(res.Replies)-1] != "sub done" {
		t.Fatalf("replies: %v", res.Replies)
	}

	// 子会话持久化（可重开查看）
	sess, err := OpenSession(dataDir, res.TabID)
	if err != nil { t.Fatal(err) }
	msgs := sess.Messages()
	if len(msgs) < 2 { t.Fatalf("msgs: %d", len(msgs)) }
	if msgs[0].Role != RoleUser || !strings.Contains(msgs[0].Content, "Be concise.") {
		t.Fatalf("prompt prefix missing: %+v", msgs[0])
	}

	// 参数校验
	if _, err := l.RunSubagent(context.Background(), dataDir, "p", SubagentDef{}, "t"); err == nil {
		t.Fatal("want name error")
	}
	if _, err := l.RunSubagent(context.Background(), dataDir, "p", SubagentDef{Name: "x"}, ""); err == nil {
		t.Fatal("want task error")
	}
}
