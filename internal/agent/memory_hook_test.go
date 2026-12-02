package agent

import (
	"strings"
	"testing"

	"github.com/hj/nex-a-promax/internal/memory"
)

func TestKeywordsOf(t *testing.T) {
	kws := keywordsOf("帮我把 task events 表加上 index！please.")
	joined := strings.Join(kws, "|")
	if !strings.Contains(joined, "task") || !strings.Contains(joined, "events") || !strings.Contains(joined, "please") {
		t.Fatalf("keywords missing: %v", kws)
	}
	// 标点被剥掉
	if strings.Contains(joined, "!") {
		t.Fatalf("punctuation leaked: %v", kws)
	}
	// CJK 保留
	if !strings.Contains(joined, "表加上") {
		t.Fatalf("cjk lost: %v", kws)
	}
}

func TestMemoryContextInjection(t *testing.T) {
	dir := t.TempDir()
	st := memory.NewStore(dir, dir)
	_ = st.Add(memory.Project, "DB", "task events uses indexed offset")

	loop := &Loop{Memory: st}
	ctx := loop.memoryContext("task events 怎么去重")
	if !strings.Contains(ctx, "indexed offset") {
		t.Fatalf("memory not recalled: %q", ctx)
	}
	if !strings.HasPrefix(ctx, "Relevant long-term memory") {
		t.Fatalf("bad prefix: %q", ctx)
	}

	// 无关查询：空召回 -> 空注入
	if got := loop.memoryContext("hello world unrelated query xyz"); got != "" {
		t.Fatalf("unrelated should not recall, got %q", got)
	}

	// Memory 为 nil：恒空
	loop2 := &Loop{}
	if got := loop2.memoryContext("anything"); got != "" {
		t.Fatalf("nil memory must be empty, got %q", got)
	}
}
