package kb

import (
	"context"
	"testing"
)

// 完全无关查询不应命中高分（召回阈值 sanity：hash embedding 下分数排序仍成立）
func TestSearchScoreOrdering(t *testing.T) {
	db := testDB(t)
	s := NewStore(db)
	ctx := context.Background()
	docA := ""
	for i := 0; i < 8; i++ {
		docA += "审批拦截器 hook 点作用域裁决维度。\n\n"
	}
	docB := ""
	for i := 0; i < 8; i++ {
		docB += "向量检索 embedding 余弦相似度分数排序。\n\n"
	}
	if err := s.AddDoc(ctx, "approval.md", docA, nil); err != nil {
		t.Fatal(err)
	}
	if err := s.AddDoc(ctx, "vector.md", docB, nil); err != nil {
		t.Fatal(err)
	}
	hits, err := s.Search(HashEmbed("审批拦截器的维度"), 4)
	if err != nil || len(hits) == 0 {
		t.Fatalf("search: %v err=%v", hits, err)
	}
	// 分数降序
	for i := 1; i < len(hits); i++ {
		if hits[i].Score > hits[i-1].Score {
			t.Fatalf("scores not descending: %v > %v at %d", hits[i].Score, hits[i-1].Score, i)
		}
	}
	// top1 应来自 approval.md（同主题），而不是 vector.md
	if hits[0].DocName != "approval.md" {
		t.Fatalf("top hit doc = %s (%.3f), want approval.md", hits[0].DocName, hits[0].Score)
	}
}

// topK 截断：命中的块多于 topK 时只返回 topK 条
func TestSearchTopKTruncation(t *testing.T) {
	db := testDB(t)
	s := NewStore(db)
	doc := ""
	for i := 0; i < 30; i++ {
		doc += "知识库分块段落，用于验证 topK 截断行为。内容" + string(rune(0x4e00+i)) + "。\n\n"
	}
	if err := s.AddDoc(context.Background(), "big.md", doc, nil); err != nil {
		t.Fatal(err)
	}
	docs, _ := s.ListDocs()
	if docs[0].ChunkCount < 3 {
		t.Fatalf("want >=3 chunks, got %d", docs[0].ChunkCount)
	}
	hits, err := s.Search(HashEmbed("知识库分块段落"), 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 2 {
		t.Fatalf("want exactly topK=2 hits, got %d", len(hits))
	}
	// topK=0 落默认 5
	hits5, err := s.Search(HashEmbed("知识库分块段落"), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits5) > 5 {
		t.Fatalf("default topK cap 5, got %d", len(hits5))
	}
}

// Cosine 相同向量 = 1，正交向量 = 0（阈值语义基础）
func TestCosineBasic(t *testing.T) {
	a := HashEmbed("审批拦截器")
	b := HashEmbed("审批拦截器")
	if c := Cosine(a, b); c < 0.999 {
		t.Fatalf("identical vectors should be ~1, got %v", c)
	}
	c := HashEmbed("完全不同的内容")
	d := HashEmbed("毫无关系的另外一段")
	if Cosine(c, d) > 0.9 {
		t.Fatal("unrelated vectors should not score ~1")
	}
}