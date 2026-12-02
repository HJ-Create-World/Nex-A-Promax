package agent

import (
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
	hits, err := l.KB.Search(kb.HashEmbed(req.Query), req.TopK)
	if err != nil {
		return "", err
	}
	if len(hits) == 0 {
		return "No matching knowledge found.", nil
	}
	var b strings.Builder
	b.WriteString("Knowledge base results:\n")
	for i, h := range hits {
		fmt.Fprintf(&b, "%d. [%s#%d] (score %.3f) %s\n", i+1, h.DocName, h.Seq, h.Score, h.Text)
	}
	return b.String(), nil
}
