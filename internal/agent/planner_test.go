package agent

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hj/nex-a-promax/internal/provider"
)

func TestPlannerForTabRoundTrip(t *testing.T) {
	l := &Loop{Planners: map[string]string{}, Efforts: map[string]string{}, cancels: map[string]context.CancelFunc{}}
	if got := l.PlannerForTab("t1"); got != "" {
		t.Fatalf("want empty planner, got %q", got)
	}
	l.SetPlannerForTab("t1", "glm")
	if got := l.PlannerForTab("t1"); got != "glm" {
		t.Fatalf("want glm, got %q", got)
	}
	l.SetPlannerForTab("t1", "") // 关闭
	if got := l.PlannerForTab("t1"); got != "" {
		t.Fatalf("want empty after clear, got %q", got)
	}
}

func TestPlanWithPlanner(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.(http.Flusher).Flush()
		w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"step1 then step2\"}}]}\n\n"))
		w.Write([]byte("data: [DONE]\n\n"))
	}))
	defer srv.Close()

	reg := provider.NewRegistry()
	reg.Upsert(provider.ProviderConfig{ID: "pl", Wire: provider.WireOpenAICompat, BaseURL: srv.URL, Model: "pl-model"})
	reg.Upsert(provider.ProviderConfig{ID: "main", Wire: provider.WireOpenAICompat, BaseURL: srv.URL, Model: "main-model"})

	dir := t.TempDir()
	keys := provider.NewFileKeyStore(dir)
	keys.Set("pl", "k-pl")
	l := NewLoop(reg, keys, nil, LoopEvents{})
	l.SetPlannerForTab("t1", "pl")
	plan := l.planWithPlanner(context.Background(), "t1", "do the thing")
	if !strings.HasPrefix(plan, "[plan] ") || !strings.Contains(plan, "step1") {
		t.Fatalf("unexpected plan: %q", plan)
	}

	// 未设置 planner → 空
	l2 := NewLoop(reg, keys, nil, LoopEvents{})
	if got := l2.planWithPlanner(context.Background(), "t1", "x"); got != "" {
		t.Fatalf("want empty plan, got %q", got)
	}

	// planner provider 不存在 → 空且不 panic
	l.SetPlannerForTab("t1", "ghost")
	if got := l.planWithPlanner(context.Background(), "t1", "x"); got != "" {
		t.Fatalf("want empty for ghost, got %q", got)
	}
}