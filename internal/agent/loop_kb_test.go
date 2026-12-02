package agent

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/hj/nex-a-promax/internal/kb"
	"github.com/hj/nex-a-promax/internal/provider"

	_ "modernc.org/sqlite"
)

func TestLoopKnowledgeSearch(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, s := range []string{
		"CREATE TABLE kb_docs (doc_id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL UNIQUE, source TEXT NOT NULL DEFAULT 'manual', chunk_count INTEGER NOT NULL DEFAULT 0, dim INTEGER NOT NULL DEFAULT 0, created_at TEXT NOT NULL DEFAULT (datetime('now')), updated_at TEXT NOT NULL DEFAULT (datetime('now')))",
		"CREATE TABLE kb_chunks (chunk_id INTEGER PRIMARY KEY AUTOINCREMENT, doc_id INTEGER NOT NULL REFERENCES kb_docs(doc_id) ON DELETE CASCADE, seq INTEGER NOT NULL, text TEXT NOT NULL, vector TEXT NOT NULL, dim INTEGER NOT NULL)",
	} {
		if _, err := db.Exec(s); err != nil {
			t.Fatal(err)
		}
	}
	kbs := kb.NewStore(db)
	ctx := context.Background()
	if err := kbs.AddDoc(ctx, "arch.md", "审批拦截器有三个正交维度：hook 点、作用域、裁决。tool.before 在工具执行前拦截。", nil); err != nil {
		t.Fatal(err)
	}

	l := &Loop{tools: fakeExec{}, KB: kbs}

	// 工具定义包含 knowledge_search
	defs := l.mergedToolDefs()
	found := false
	for _, d := range defs {
		if d.Name == "knowledge_search" {
			found = true
		}
	}
	if !found {
		t.Fatal("knowledge_search not in defs")
	}

	// 命中
	out, err := l.routeExecute(context.Background(), "knowledge_search", `{"query":"审批拦截器的维度","top_k":3}`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "arch.md") || !strings.Contains(out, "Knowledge base results") {
		t.Fatalf("search out: %s", out)
	}

	// 无 KB
	l2 := &Loop{tools: fakeExec{}}
	out2, err := l2.routeExecute(context.Background(), "knowledge_search", `{"query":"x"}`)
	if err != nil {
		t.Fatal(err)
	}
	if out2 != "knowledge base not configured" {
		t.Fatalf("nil KB: %s", out2)
	}

	// 空查询报错
	if _, err := l.routeExecute(context.Background(), "knowledge_search", `{"query":""}`); err == nil {
		t.Fatal("want error for empty query")
	}

	// 空库返回无命中
	emptyDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer emptyDB.Close()
	for _, s := range []string{
		"CREATE TABLE kb_docs (doc_id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL UNIQUE, source TEXT NOT NULL DEFAULT 'manual', chunk_count INTEGER NOT NULL DEFAULT 0, dim INTEGER NOT NULL DEFAULT 0, created_at TEXT NOT NULL DEFAULT (datetime('now')), updated_at TEXT NOT NULL DEFAULT (datetime('now')))",
		"CREATE TABLE kb_chunks (chunk_id INTEGER PRIMARY KEY AUTOINCREMENT, doc_id INTEGER NOT NULL REFERENCES kb_docs(doc_id) ON DELETE CASCADE, seq INTEGER NOT NULL, text TEXT NOT NULL, vector TEXT NOT NULL, dim INTEGER NOT NULL)",
	} {
		if _, err := emptyDB.Exec(s); err != nil {
			t.Fatal(err)
		}
	}
	l3 := &Loop{tools: fakeExec{}, KB: kb.NewStore(emptyDB)}
	out3, err := l3.routeExecute(context.Background(), "knowledge_search", `{"query":"anything"}`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out3, "No matching knowledge") {
		t.Fatalf("empty KB: %s", out3)
	}
	_ = provider.TokenUsage{}
}
