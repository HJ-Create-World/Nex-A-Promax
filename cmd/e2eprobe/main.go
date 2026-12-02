package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"time"

	"github.com/hj/nex-a-promax/internal/agent"
	"github.com/hj/nex-a-promax/internal/approval"
	"github.com/hj/nex-a-promax/internal/provider"
)

// 进程内复现云宿主 runner 卡死：真实 Loop + mock openai-compat
func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("MOCK HIT")
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"mock-reply-ok\"}}]}\n\n"))
		w.Write([]byte("data: [DONE]\n\n"))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	dataDir, _ := os.MkdirTemp("", "e2e")
	defer os.RemoveAll(dataDir)

	reg := provider.NewRegistry()
	if err := reg.Upsert(provider.ProviderConfig{ID: "e2e", Wire: provider.WireOpenAICompat, BaseURL: srv.URL + "/v1", Model: "e2e-mock"}); err != nil {
		fmt.Println("upsert err:", err)
		return
	}
	keys := provider.NewFileKeyStore(dataDir)
	keys.Set("e2e", "mock-key")

	loop := agent.NewLoop(reg, keys, nil, agent.LoopEvents{})
	loop.Approval, _ = approval.NewInterceptor(filepath.Join(dataDir, "hooks.json"), approval.NewUIApprover(func(event string, data ...interface{}) {
		fmt.Println("APPROVAL EMIT:", event, data)
	}))
	sess, err := agent.OpenSession(dataDir, "e2e-tab")
	if err != nil { fmt.Println("OpenSession err:", err); return }

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- loop.RunTurnForTab(ctx, sess, "e2e-tab", "hello mock")
	}()
	select {
	case err := <-done:
		if err != nil {
			fmt.Println("TURN ERR:", err)
		} else {
			msgs := sess.Messages()
			fmt.Println("TURN OK, messages:", len(msgs), "last:", msgs[len(msgs)-1].Content)
		}
	case <-ctx.Done():
		fmt.Println("TURN STUCK (15s timeout) — deadlock reproduced")
	}
}