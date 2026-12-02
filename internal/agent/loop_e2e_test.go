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

	"github.com/hj/nex-a-promax/internal/provider"
	"github.com/hj/nex-a-promax/internal/tool"
)

// sseChunk 构造一个 openai-compat 流式 chunk
func sseChunk(delta map[string]any, finish string, usage map[string]any) string {
	ch := map[string]any{
		"id": "chatcmpl-mock", "object": "chat.completion.chunk", "created": 1700000000, "model": "mock",
		"choices": []any{map[string]any{"index": 0, "delta": delta, "finish_reason": finish}},
	}
	if usage != nil {
		ch["choices"] = []any{}
		ch["usage"] = usage
	}
	b, _ := json.Marshal(ch)
	return "data: " + string(b) + "\n\n"
}

func sseToolCallDelta(id, name, args string) map[string]any {
	return map[string]any{
		"role": "assistant",
		"tool_calls": []any{map[string]any{
			"index": 0, "id": id, "type": "function",
			"function": map[string]any{"name": name, "arguments": args},
		}},
	}
}

// fakeSSE 模拟 openai-compat 流式端点：
// 第 1 轮返回 tool_call(list_dir)，第 2 轮返回 tool_call(read_file)，第 3 轮返回纯文本。
func fakeSSE(t *testing.T) *httptest.Server {
	round := 0
	var mu sync.Mutex
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		round++
		n := round
		mu.Unlock()

		var req map[string]any
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("bad request json: %v", err)
			return
		}
		if req["model"] == "" {
			t.Error("missing model")
		}
		if _, ok := req["stream"]; !ok {
			t.Error("request not streaming")
		}

		w.Header().Set("Content-Type", "text/event-stream")
		flusher := w.(http.Flusher)
		emit := func(s string) { _, _ = w.Write([]byte(s)); flusher.Flush() }

		switch n {
		case 1:
			emit(sseChunk(sseToolCallDelta("call_1", "list_dir", "{\"path\":\".\"}"), "", nil))
			emit(sseChunk(map[string]any{}, "tool_calls", nil))
			emit(sseChunk(nil, "", map[string]any{"prompt_tokens": 10, "completion_tokens": 5, "total_tokens": 15}))
			emit("data: [DONE]\n\n")
		case 2:
			emit(sseChunk(sseToolCallDelta("call_2", "read_file", "{\"path\":\"hello.txt\"}"), "", nil))
			emit(sseChunk(map[string]any{}, "tool_calls", nil))
			emit(sseChunk(nil, "", map[string]any{"prompt_tokens": 30, "completion_tokens": 8, "total_tokens": 38}))
			emit("data: [DONE]\n\n")
		default:
			emit(sseChunk(map[string]any{"role": "assistant", "content": "目录里有 hello.txt，内容已读取。"}, "stop", nil))
			emit(sseChunk(nil, "", map[string]any{"prompt_tokens": 55, "completion_tokens": 12, "total_tokens": 67}))
			emit("data: [DONE]\n\n")
		}
	}))
}

// eventCollector 收集 loop 回调
type eventCollector struct {
	mu      sync.Mutex
	deltas  []string
	tools   []string
	results []string
	done    bool
	doneErr error
}

func (c *eventCollector) events() LoopEvents {
	return LoopEvents{
		OnTextDelta: func(tabID, text string) {
			c.mu.Lock(); defer c.mu.Unlock()
			c.deltas = append(c.deltas, text)
		},
		OnToolCall: func(tabID string, call provider.WireToolCall, phase string) {
			c.mu.Lock(); defer c.mu.Unlock()
			if phase == "start" {
				c.tools = append(c.tools, call.Function.Name)
			}
		},
		OnToolResult: func(tabID, toolCallID, name, result string, err bool) {
			c.mu.Lock(); defer c.mu.Unlock()
			c.results = append(c.results, name+":"+result)
		},
		OnTurnDone: func(tabID string, usage provider.TokenUsage, err error) {
			c.mu.Lock(); defer c.mu.Unlock()
			c.done = true
			c.doneErr = err
		},
	}
}

func TestLoopEndToEndWithTools(t *testing.T) {
	srv := fakeSSE(t)
	defer srv.Close()

	dir := t.TempDir()
	mgr, err := NewManager(dir)
	if err != nil {
		t.Fatal(err)
	}
	tab, err := mgr.CreateTabForTab("e2e")
	if err != nil {
		t.Fatal(err)
	}
	sess, err := mgr.GetSessionForTab(tab.ID)
	if err != nil {
		t.Fatal(err)
	}

	reg := provider.NewRegistry()
	reg.Register(provider.ProviderConfig{ID: "mock", Name: "Mock", Wire: provider.WireOpenAICompat, BaseURL: srv.URL, Model: "mock-model"})
	if err := reg.SetDefaultForTab("mock"); err != nil {
		t.Fatal(err)
	}

	keys := provider.NewFileKeyStore(filepath.Join(dir, "keys"))
	if err := keys.Set("mock", "sk-test"); err != nil {
		t.Fatal(err)
	}

	workDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(workDir, "hello.txt"), []byte("hello nex-a"), 0o644); err != nil {
		t.Fatal(err)
	}
	exec := tool.NewBuiltin(workDir)

	col := &eventCollector{}
	loop := NewLoop(reg, keys, exec, col.events())

	if err := loop.RunTurnForTab(context.Background(), sess, tab.ID, "看看目录里有什么文件"); err != nil {
		t.Fatalf("turn failed: %v", err)
	}

	col.mu.Lock()
	defer col.mu.Unlock()
	if !col.done || col.doneErr != nil {
		t.Fatalf("turn not done cleanly: done=%v err=%v", col.done, col.doneErr)
	}
	if len(col.tools) != 2 || col.tools[0] != "list_dir" || col.tools[1] != "read_file" {
		t.Fatalf("tool sequence wrong: %v", col.tools)
	}
	if len(col.deltas) == 0 || !strings.Contains(strings.Join(col.deltas, ""), "hello.txt") {
		t.Fatalf("final text missing: %v", col.deltas)
	}
	if len(col.results) != 2 {
		t.Fatalf("expected 2 tool results, got %d", len(col.results))
	}

	msgs := sess.Messages()
	var sawToolMsg bool
	for _, m := range msgs {
		if m.Role == RoleTool && m.ToolCallID == "call_2" {
			sawToolMsg = true
			if !strings.Contains(m.Content, "hello nex-a") {
				t.Fatalf("tool result content wrong: %s", m.Content)
			}
		}
	}
	if !sawToolMsg {
		t.Fatal("tool message with call_2 not persisted")
	}
}
