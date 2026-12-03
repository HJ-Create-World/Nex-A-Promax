package search

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hj/nex-a-promax/internal/agent"
)

func writeSession(t *testing.T, dir, tab string, msgs []agent.Message) {
	t.Helper()
	p := filepath.Join(dir, "sessions", "session_"+tab+".jsonl")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, m := range msgs {
		raw, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		b.Write(raw)
		b.WriteByte(10)
	}
	if err := os.WriteFile(p, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSearchBasic(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	writeSession(t, dir, "alpha", []agent.Message{
		{ID: "u1", Role: agent.RoleUser, Content: "deploy the staging server", CreatedAt: now},
		{ID: "a1", Role: agent.RoleAssistant, Content: "Deploying to staging now.", CreatedAt: now},
	})
	writeSession(t, dir, "beta", []agent.Message{
		{ID: "u2", Role: agent.RoleUser, Content: "totally unrelated", CreatedAt: now},
	})
	res, err := Search(dir, "STAGING", 10, 10)
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 2 {
		t.Fatalf("total = %d want 2", res.Total)
	}
	if len(res.Groups["alpha"]) != 2 {
		t.Fatalf("alpha hits = %d want 2", len(res.Groups["alpha"]))
	}
	if _, ok := res.Groups["beta"]; ok {
		t.Fatal("beta should not match")
	}
	if !strings.Contains(res.Groups["alpha"][0].Snippet, "deploy the staging") {
		t.Errorf("snippet = %q", res.Groups["alpha"][0].Snippet)
	}
}

func TestSearchLimitsAndCorrupt(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	writeSession(t, dir, "cap", []agent.Message{
		{ID: "u1", Role: agent.RoleUser, Content: "needle one", CreatedAt: now},
		{ID: "a1", Role: agent.RoleAssistant, Content: "needle two", CreatedAt: now},
		{ID: "a2", Role: agent.RoleAssistant, Content: "needle three", CreatedAt: now},
	})
	// 坏行 + 空 tab 名文件
	p := filepath.Join(dir, "sessions", "session_corrupt.jsonl")
	if err := os.WriteFile(p, []byte("not-json\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := Search(dir, "needle", 2, 10)
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 2 {
		t.Fatalf("per-tab cap: total = %d want 2", res.Total)
	}
	if _, ok := res.Groups["corrupt"]; ok {
		t.Fatal("corrupt lines should be skipped")
	}
	if _, err := Search(dir, "  ", 5, 5); err == nil {
		t.Fatal("empty query should error")
	}
}

