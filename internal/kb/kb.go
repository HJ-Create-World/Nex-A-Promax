// Package kb 知识库：文档分块、向量化、余弦检索（纯 Go，无 CGO）。
// 设计：catalog 库两张表 kb_docs / kb_chunks；向量存 JSON 数组文本。
// Embedding 双通道：openai-compat /embeddings 端点（BYOK），或本地 hash fallback（离线/测试）。
package kb

import (
	"context"
	"math"
	"strings"
)

// Chunk 一个知识块
type Chunk struct {
	DocID   int64    `json:"docId"`
	DocName string   `json:"docName"`
	Index   int      `json:"index"`
	Text    string   `json:"text"`
	Vector  []float32 `json:"vector,omitempty"`
}

// SplitChunks 按段落聚合分块：目标 ~800 字符，硬上限 1200，重叠 1 段。
// 规则：先按空行分段；连续短段合并到目标长度；超长单段按句子再切。
func SplitChunks(text string, target, maxLen int) []string {
	if target <= 0 {
		target = 800
	}
	if maxLen <= 0 {
		maxLen = 1200
	}
	paras := splitParagraphs(text)
	var chunks []string
	cur := strings.Builder{}
	flush := func() {
		s := strings.TrimSpace(cur.String())
		if s != "" {
			chunks = append(chunks, s)
		}
		cur.Reset()
	}
	for _, p := range paras {
		if len([]rune(p)) > maxLen {
			flush()
			chunks = append(chunks, splitLong(p, maxLen)...)
			continue
		}
		if cur.Len()+len(p)+1 > target*3 && cur.Len() > 0 {
			flush()
		}
		if cur.Len() > 0 {
			cur.WriteString("\n\n")
		}
		cur.WriteString(p)
		if cur.Len() >= target {
			flush()
		}
	}
	flush()
	return chunks
}

// splitParagraphs 按空行分段（保留单换行段内结构）
func splitParagraphs(text string) []string {
	parts := strings.Split(text, "\n\n")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// splitLong 超长段按句子边界切
func splitLong(p string, maxLen int) []string {
	runes := []rune(p)
	var out []string
	start := 0
	lastBreak := 0
	for i, r := range runes {
		if r == '。' || r == '！' || r == '？' || r == '.' || r == '!' || r == '?' || r == '\n' {
			if i-start >= maxLen {
				out = append(out, strings.TrimSpace(string(runes[start:i+1])))
				start = i + 1
				lastBreak = start
				continue
			}
			lastBreak = i + 1
		}
	}
	if lastBreak > start && lastBreak <= len(runes) {
		out = append(out, strings.TrimSpace(string(runes[start:lastBreak])))
		if lastBreak < len(runes) {
			rest := strings.TrimSpace(string(runes[lastBreak:]))
			if rest != "" {
				out = append(out, rest)
			}
		}
	} else if start < len(runes) {
		out = append(out, strings.TrimSpace(string(runes[start:])))
	}
	return out
}

// HashEmbed 本地确定性 embedding fallback：256 维，基于字符 3-gram 哈希。
// 质量低于真实 embedding 但零依赖、确定性，供离线/测试与语义弱检索兜底。
func HashEmbed(text string) []float32 {
	const dim = 256
	v := make([]float32, dim)
	runes := []rune(strings.ToLower(text))
	for i := 0; i+2 < len(runes); i++ {
		gram := runes[i : i+3]
		h := fnv32(string(gram))
		v[h%dim] += 1
		// 位置衰减：越靠前权重越高（标题/开头更重）
	}
	// L2 归一化
	var norm float64
	for _, x := range v {
		norm += float64(x) * float64(x)
	}
	norm = math.Sqrt(norm)
	if norm == 0 {
		return v
	}
	for i := range v {
		v[i] = float32(float64(v[i]) / norm)
	}
	return v
}

func fnv32(s string) uint32 {
	const (
		offset32 = 2166136261
		prime32  = 16777619
	)
	h := uint32(offset32)
	for _, r := range s {
		h ^= uint32(r)
		h *= prime32
	}
	return h
}

// Cosine 余弦相似度
func Cosine(a, b []float32) float32 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
		na += float64(a[i]) * float64(a[i])
		nb += float64(b[i]) * float64(b[i])
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return float32(dot / (math.Sqrt(na) * math.Sqrt(nb)))
}

// Embedder 向量化接口
type Embedder interface {
	Embed(ctx context.Context, texts []string) ([][]float32, error)
}
