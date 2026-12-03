package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hj/nex-a-promax/internal/kb"
)

// knowledgeSearch 执行知识检索：query → HashEmbed（真实 embedding 走 app 层注入的 embedder）→ topK。
// 入参 {"query": "...", "top_k": 5}
func (l *Loop) knowledgeSearch(input string) (string, error) {
	var req struct {
		Query string `json:"query"`
		TopK  int    `json:"top_k"`
	}
	if err := json.Unmarshal([]byte(input), &req); err != nil {
		return "", fmt.Errorf("knowledge_search args: %w", err)
	}
	if strings.TrimSpace(req.Query) == "" {
		return "", fmt.Errorf("knowledge_search: query required")
	}
	if req.TopK <= 0 {
		req.TopK = 5
	}
	if l.KB == nil {
		return "knowledge base not configured", nil
	}
	return l.knowledgeSearchCited("", input)
}

// knowledgeSearchCited 【知识N】引用溯源版：结果带编号并登记 citations[tabID]
func (l *Loop) knowledgeSearchCited(tabID, input string) (string, error) {
	var req struct {
		Query string `json:"query"`
		TopK  int    `json:"top_k"`
	}
	if err := json.Unmarshal([]byte(input), &req); err != nil {
		return "", fmt.Errorf("knowledge_search args: %w", err)
	}
	if strings.TrimSpace(req.Query) == "" {
		return "", fmt.Errorf("knowledge_search: query required")
	}
	if req.TopK <= 0 {
		req.TopK = 5
	}
	if l.KB == nil {
		return "knowledge base not configured", nil
	}
	qvec := kb.HashEmbed(req.Query)
	if l.KBEmbedder != nil {
		vecs, err := l.KBEmbedder.Embed(context.Background(), []string{req.Query})
		if err == nil && len(vecs) == 1 {
			qvec = vecs[0]
		}
	}
	hits, err := l.KB.Search(qvec, req.TopK)
	if err != nil {
		return "", err
	}
	if len(hits) == 0 {
		return "No matching knowledge found.", nil
	}
	var b strings.Builder
	b.WriteString("Knowledge base results (cite as 【知识N】 when you use them):\n")
	if tabID != "" {
		l.mu.Lock()
		if l.citations == nil {
			l.citations = map[string]map[int]kb.Hit{}
		}
		m := l.citations[tabID]
		if m == nil {
			m = map[int]kb.Hit{}
			l.citations[tabID] = m
		}
		l.mu.Unlock()
		for i, h := range hits {
			m[i+1] = h
		}
	}
	for i, h := range hits {
		fmt.Fprintf(&b, "【知识%d】 [%s#%d] (score %.3f) %s\n", i+1, h.DocName, h.Seq, h.Score, h.Text)
	}
	return b.String(), nil
}

// CitationsFor 某 tab 最近一轮 knowledge_search 的引用映射（编号 → 命中）
func (l *Loop) CitationsFor(tabID string) map[int]kb.Hit {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := map[int]kb.Hit{}
	if l.citations == nil {
		return out
	}
	for n, h := range l.citations[tabID] {
		out[n] = h
	}
	return out
}
