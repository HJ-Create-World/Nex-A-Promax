package agent

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/hj/nex-a-promax/internal/approval"
	"github.com/hj/nex-a-promax/internal/provider"
	"github.com/hj/nex-a-promax/internal/tool"
)

// scriptedSSE 可脚本化的假 DeepSeek：handlers 逐轮消费
func scriptedSSE(t *testing.T, handlers []func(emit func(string))) *httptest.Server {
	round := 0
	var mu sync.Mutex
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		n := round
		round++
		mu.Unlock()
		_ = json.NewDecoder(r.Body).Decode(&map[string]any{})

		w.Header().Set("Content-Type", "text/event-stream")
		fl := w.(http.Flusher)
		emit := func(s string) { _, _ = w.Write([]byte(s)); fl.Flush() }
		if n < len(handlers) {
			handlers[n](emit)
		} else {
			emit(sseChunk(map[string]any{}, "stop", nil))
			emit("[DONE]")
		}
	}))
}

// 场景：模型调 run_command 执行含 "danger" 的命令 -> deny 规则拦截 -> 模型收到 denial -> 纯文本收尾
func TestLoopApprovalDeny(t *testing.T) {
	srv := scriptedSSE(t, []func(emit func(string)){
		func(emit func(string)) {
			emit(sseChunk(sseToolCallDelta("call_1", "run_command", `{"command":"danger-cmd"}`), "", nil))
			emit(sseChunk(map[string]any{}, "tool_calls", nil))
			emit("[DONE]")
		},
		func(emit func(string)) {
			emit(sseChunk(map[string]any{"content": "blocked, giving up"}, "", nil))
			emit(sseChunk(map[string]any{}, "stop", nil))
			emit("[DONE]")
		},
	})
	defer srv.Close()

	dir := t.TempDir()
	mgr, _ := NewManager(dir)
	tab, _ := mgr.CreateTabForTab("ap")
	sess, _ := mgr.GetSessionForTab(tab.ID)

	reg := provider.NewRegistry()
	reg.Register(provider.ProviderConfig{ID: "mock", Name: "Mock", Wire: provider.WireOpenAICompat, BaseURL: srv.URL, Model: "m"})
	_ = reg.SetDefaultForTab("mock")
	keys := provider.NewFileKeyStore(filepath.Join(dir, "keys"))
	_ = keys.Set("mock", "sk")

	hooks := filepath.Join(dir, "hooks.json")
	_ = os.WriteFile(hooks, []byte(`{"rules":[{"name":"no-danger","hookPoint":"tool.before","scope":"tool","match":"run_command","inputContains":"danger","verdict":"deny","reason":"unsafe"}]}`), 0o644)
	in, err := approval.NewInterceptor(hooks, nil)
	if err != nil {
		t.Fatal(err)
	}

	loop := NewLoop(reg, keys, tool.NewBuiltin(dir), LoopEvents{})
	loop.Approval = in

	if err := loop.RunTurnForTab(context.Background(), sess, tab.ID, "run danger cmd"); err != nil {
		t.Fatal(err)
	}

	msgs := sess.Messages()
	if len(msgs) != 4 {
		t.Fatalf("want 4 messages, got %d", len(msgs))
	}
	denied := msgs[2]
	if denied.Role != RoleTool || !strings.Contains(denied.Content, "approval denied") || !strings.Contains(denied.Content, "unsafe") {
		t.Fatalf("denial not propagated: %+v", denied)
	}
	if !strings.Contains(msgs[3].Content, "blocked") {
		t.Fatalf("final text missing: %+v", msgs[3])
	}
}
