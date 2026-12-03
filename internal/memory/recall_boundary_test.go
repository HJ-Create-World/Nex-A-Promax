package memory

import (
	"testing"
)

// Recall 边界：limit<=0 落默认 10；关键词大小写不敏感；零命中返回空 slice（非 nil 行为一致）
func TestRecallLimitAndCaseFold(t *testing.T) {
	st := NewStore(t.TempDir(), t.TempDir())
	for i := 0; i < 14; i++ {
		_ = st.Add(Global, "notes", "user prefers tabs alignment note"+string(rune('A'+i)))
	}
	// limit 0 → 默认 10
	hits := st.Recall([]string{"tabs"}, 0)
	if len(hits) != 10 {
		t.Fatalf("default limit 10, got %d", len(hits))
	}
	// 大小写不敏感
	hits = st.Recall([]string{"TABS"}, 5)
	if len(hits) == 0 {
		t.Fatal("case-insensitive match failed")
	}
	// 无命中 → 空 slice
	hits = st.Recall([]string{"zzz-nope"}, 5)
	if len(hits) != 0 {
		t.Fatalf("want zero hits, got %d", len(hits))
	}
	// 空关键词被跳过（不 panic）
	hits = st.Recall([]string{"", ""}, 5)
	if len(hits) != 0 {
		t.Fatalf("empty keywords should not match all, got %d", len(hits))
	}
}

// Recall 跨层打分：两关键词命中 > 单关键词；跨层合并后按分数排序
func TestRecallCrossLayerScoring(t *testing.T) {
	st := NewStore(t.TempDir(), t.TempDir())
	_ = st.Add(Global, "prefs", "dark theme theme colors")
	_ = st.Add(Project, "notes", "dark theme only")
	hits := st.Recall([]string{"dark", "theme"}, 5)
	if len(hits) < 2 {
		t.Fatalf("want >=2 hits, got %d", len(hits))
	}
	// 两文本各命中 2 关键词同分 → 按 text 字典序 tie-break（"dark theme only" < "dark theme theme colors"）,	if hits[0].Text != "dark theme only" {,		t.Fatalf("top hit = %q, want lexicographic tie-break winner", hits[0].Text),	},	if hits[1].Text != "dark theme theme colors" {,		t.Fatalf("second hit = %q", hits[1].Text),	}
}

// Delete 不存在的文本：不报错也不改动其他条目
func TestDeleteMissingNoop(t *testing.T) {
	st := NewStore(t.TempDir(), t.TempDir())
	_ = st.Add(Global, "s", "keep me")
	if err := st.Delete(Global, "not present"); err != nil {
		t.Fatalf("delete missing should be noop, got %v", err)
	}
	hits, err := st.List(Global)
	if err != nil || len(hits) != 1 || hits[0].Text != "keep me" {
		t.Fatalf("list after noop delete: %v err=%v", hits, err)
	}
}