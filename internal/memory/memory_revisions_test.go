package memory

import (
	"strings"
	"testing"
)

func TestProposeAndApprove(t *testing.T) {
	st := NewStore(t.TempDir(), t.TempDir())
	r1, err := st.Propose(Global, OpAdd, "prefs", "likes dark mode")
	if err != nil {
		t.Fatal(err)
	}
	// 幂等
	r2, err := st.Propose(Global, OpAdd, "prefs", "likes dark mode")
	if err != nil || r2.ID != r1.ID {
		t.Fatalf("idempotent failed: %v vs %v err=%v", r1.ID, r2.ID, err)
	}
	pending := st.ListRevisions("pending")
	if len(pending) != 1 {
		t.Fatalf("want 1 pending, got %d", len(pending))
	}
	res, err := st.Resolve(r1.ID, true)
	if err != nil || res.Status != StatusApproved {
		t.Fatalf("resolve failed: %+v err=%v", res, err)
	}
	// MEMORY.md 已落
	hits := st.Recall([]string{"dark"}, 5)
	if len(hits) == 0 || !strings.Contains(hits[0].Text, "dark mode") {
		t.Fatalf("approved text not in memory: %+v", hits)
	}
	// 重复裁决报错
	if _, err := st.Resolve(r1.ID, true); err == nil || !strings.Contains(err.Error(), "already") {
		t.Fatalf("want already error, got %v", err)
	}
}

func TestProposeRejectAndDelete(t *testing.T) {
	st := NewStore(t.TempDir(), t.TempDir())
	_ = st.Add(Global, "facts", "old fact")
	r, err := st.Propose(Global, OpDel, "", "old fact")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Resolve(r.ID, false); err != nil {
		t.Fatal(err)
	}
	// 拒绝后条目仍在
	hits := st.Recall([]string{"old fact"}, 5)
	if len(hits) == 0 {
		t.Fatal("rejected delete should not remove entry")
	}
	if revs := st.ListRevisions("rejected"); len(revs) != 1 {
		t.Fatalf("want 1 rejected, got %d", len(revs))
	}
}

func TestProposeEmptyText(t *testing.T) {
	st := NewStore(t.TempDir(), t.TempDir())
	if _, err := st.Propose(Global, OpAdd, "", ""); err == nil {
		t.Fatal("want error for empty text")
	}
}