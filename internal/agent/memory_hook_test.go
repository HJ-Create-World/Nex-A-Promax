package agent

import (
	"strings"
	"testing"

	"github.com/hj/nex-a-promax/internal/memory"
)

func TestProposeMemoryRouting(t *testing.T) {
	st := memory.NewStore(t.TempDir(), t.TempDir())
	l := NewLoop(nil, nil, nil, LoopEvents{})
	l.Memory = st
	out, err := l.proposeMemory(`{"op":"add","layer":"global","section":"prefs","text":"user likes tea"}`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "proposed") || !strings.Contains(out, "rev-") {
		t.Fatalf("unexpected output: %s", out)
	}
	if len(st.ListRevisions("pending")) != 1 {
		t.Fatal("want 1 pending revision")
	}
	// 校验错误路径
	if _, err := l.proposeMemory(`{"op":"x","layer":"global","text":"y"}`); err == nil {
		t.Fatal("want op error")
	}
	if _, err := l.proposeMemory(`{"op":"add","layer":"bogus","text":"y"}`); err == nil {
		t.Fatal("want layer error")
	}
	// 未配置 memory
	l2 := NewLoop(nil, nil, nil, LoopEvents{})
	if _, err := l2.proposeMemory(`{"op":"add","layer":"global","text":"y"}`); err == nil || !strings.Contains(err.Error(), "not configured") {
		t.Fatalf("want not configured, got %v", err)
	}
}