package kb

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
	_ "modernc.org/sqlite/vec"
)

func testDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	// 建表（与 store catalog v2 迁移一致）
	stmts := []string{
		"CREATE TABLE kb_docs (doc_id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL UNIQUE, source TEXT NOT NULL DEFAULT 'manual', chunk_count INTEGER NOT NULL DEFAULT 0, dim INTEGER NOT NULL DEFAULT 0, created_at TEXT NOT NULL DEFAULT (datetime('now')), updated_at TEXT NOT NULL DEFAULT (datetime('now')))",
		"CREATE TABLE kb_chunks (chunk_id INTEGER PRIMARY KEY AUTOINCREMENT, doc_id INTEGER NOT NULL REFERENCES kb_docs(doc_id) ON DELETE CASCADE, seq INTEGER NOT NULL, text TEXT NOT NULL, vector TEXT NOT NULL, dim INTEGER NOT NULL)",
		"CREATE INDEX idx_kb_chunks_doc ON kb_chunks(doc_id)",
		"CREATE VIRTUAL TABLE kb_vec USING vec0(embedding float[256])",
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatal(err)
		}
	}
	return db
}

const sampleDoc = `Nex-A 是一个桌面 AI Agent 工作台。Tab 即运行时，每个 Tab 对应一个独立会话。

审批拦截器有三个正交维度：hook 点、作用域、裁决。hook 点包括 tool.before 与 tool.after 等。作用域支持 global 与 project。

用量统计先落本地 SQLite，按日按模型聚合，断网可用。rewind 允许把会话回退到任意一条用户消息。`

func TestSplitChunks(t *testing.T) {
	chunks := SplitChunks(sampleDoc, 100, 200)
	if len(chunks) < 2 {
		t.Fatalf("want >=2 chunks, got %d: %v", len(chunks), chunks)
	}
	for _, c := range chunks {
		if len([]rune(c)) > 200 {
			t.Fatalf("chunk too long: %d", len([]rune(c)))
		}
	}
	// 空文档
	if got := SplitChunks("   \n\n  ", 100, 200); len(got) != 0 {
		t.Fatalf("empty doc: %v", got)
	}
}

func TestHashEmbedDeterministic(t *testing.T) {
	a := HashEmbed("hello world 你好")
	b := HashEmbed("hello world 你好")
	c := HashEmbed("different content entirely")
	if len(a) != 256 {
		t.Fatalf("dim: %d", len(a))
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatal("not deterministic")
		}
	}
	if Cosine(a, c) >= Cosine(a, b) {
		t.Fatal("self similarity should be highest")
	}
	if Cosine(a, b) < 0.99 {
		t.Fatalf("self cosine: %f", Cosine(a, b))
	}
}

func TestAddAndSearch(t *testing.T) {
	db := testDB(t)
	s := NewStore(db)
	ctx := context.Background()
	if err := s.AddDoc(ctx, "arch.md", sampleDoc, nil); err != nil {
		t.Fatal(err)
	}
	if err := s.AddDoc(ctx, "usage.md", "用量按日聚合落 SQLite。审批支持 allow/deny/replace。", nil); err != nil {
		t.Fatal(err)
	}
	docs, err := s.ListDocs()
	if err != nil || len(docs) != 2 {
		t.Fatalf("docs: %v err=%v", docs, err)
	}
	// 语义近检索：用查询文本 hash 向量
	hits, err := s.Search(HashEmbed("审批拦截器的维度"), 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) == 0 {
		t.Fatal("no hits")
	}
	if hits[0].Score <= 0 {
		t.Fatalf("top score: %v", hits[0].Score)
	}
	t.Logf("top hit: doc=%s score=%.3f text=%.40s", hits[0].DocName, hits[0].Score, hits[0].Text)
	// 删除
	if err := s.RemoveDoc("usage.md"); err != nil {
		t.Fatal(err)
	}
	docs, _ = s.ListDocs()
	if len(docs) != 1 {
		t.Fatalf("after remove: %d", len(docs))
	}
	if err := s.RemoveDoc("nope.md"); err == nil {
		t.Fatal("want error for missing doc")
	}
}

func TestSameNameReplace(t *testing.T) {
	db := testDB(t)
	s := NewStore(db)
	ctx := context.Background()
	if err := s.AddDoc(ctx, "a.md", "第一版内容", nil); err != nil {
		t.Fatal(err)
	}
	long2 := ""
	for i := 0; i < 30; i++ {
		long2 += "第二版内容段落，用于验证同名替换与分块数量。段落" + string(rune('A'+i)) + "。\n\n"
	}
	if err := s.AddDoc(ctx, "a.md", long2, nil); err != nil {
		t.Fatal(err)
	}
	docs, _ := s.ListDocs()
	if len(docs) != 1 || docs[0].ChunkCount < 2 {
		t.Fatalf("replace failed: %+v", docs)
	}
	n, _ := s.CountChunks()
	if n != docs[0].ChunkCount {
		t.Fatalf("chunks after replace: %d", n)
	}
}

func TestFallbackEmbedder(t *testing.T) {
	f := FallbackEmbedder{Primary: failingEmbedder{}}
	vs, err := f.Embed(context.Background(), []string{"hello", "world"})
	if err != nil {
		t.Fatal(err)
	}
	if len(vs) != 2 || len(vs[0]) != 256 {
		t.Fatalf("fallback: %d %d", len(vs), len(vs[0]))
	}
}

type failingEmbedder struct{}

func (failingEmbedder) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	return nil, context.DeadlineExceeded
}

func TestHTTPEmbedderError(t *testing.T) {
	// 无服务端 → 连接失败 → 非 nil error（证明错误不被吞）
	e := NewHTTPEmbedder("http://127.0.0.1:1", "m", "k")
	_, err := e.Embed(context.Background(), []string{"x"})
	if err == nil {
		t.Fatal("want error")
	}
}

// TestVecSearch KNN 路径真走通（dim=256 HashEmbed + kb_vec 镜像 + MATCH 查询）
func TestVecSearch(t *testing.T) {
	db := testDB(t)
	s := NewStore(db)
	long := strings.Repeat("alpha beta gamma delta paragraph.\n\n", 120)
	if err := s.AddDoc(context.Background(), "vec-doc", long, nil); err != nil {
		t.Fatal(err)
	}
	// 直接走 vec 路径
	q := HashEmbed("alpha beta gamma delta")
	hits, err := s.searchVec(q, 3)
	if err != nil {
		t.Fatal("searchVec:", err)
	}
	if len(hits) == 0 {
		t.Fatal("vec search returned no hits")
	}
	for _, h := range hits {
		if h.DocName != "vec-doc" {
			t.Errorf("doc name = %q want vec-doc", h.DocName)
		}
		if h.Score <= 0 || h.Score > 1 {
			t.Errorf("score out of range: %v", h.Score)
		}
	}
	// Search 主入口也应命中 vec 路径（结果一致）
	hits2, err := s.Search(q, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits2) == 0 {
		t.Fatal("Search returned no hits")
	}
	if hits2[0].DocName != hits[0].DocName {
		t.Errorf("top doc mismatch: %q vs %q", hits2[0].DocName, hits[0].DocName)
	}
}
