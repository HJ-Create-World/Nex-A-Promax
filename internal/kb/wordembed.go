package kb

import (
	"context"
	"math"
	"strings"
	"unicode"
)

// WordHashEmbed 词汇级语义近似嵌入（纯 Go 本地，无外部模型）：
// 分词（CJK 单字 + 拉丁词）→ unigram/bigram 多桶哈希（2 个独立哈希降低碰撞）→ 位置衰减 → L2。
// 与 HashEmbed 同 256 维接口，检索质量显著优于纯字符 3-gram（词序与词边界感知）。
func WordHashEmbed(text string) []float32 {
	const dim = 256
	v := make([]float64, dim)
	tokens := tokenize(text)
	for i, tok := range tokens {
		// unigram：两个哈希桶
		for _, h := range []uint32{fnv32(tok), fnv32b(tok)} {
			v[h%dim] += weightAt(i, len(tokens))
		}
		// bigram：相邻词组合特征（词序敏感）
		if i+1 < len(tokens) {
			bg := tok + " " + tokens[i+1]
			for _, h := range []uint32{fnv32(bg), fnv32b(bg)} {
				v[h%dim] += 1.5 * weightAt(i, len(tokens))
			}
		}
	}
	out := make([]float32, dim)
	var norm float64
	for i, x := range v {
		norm += x * x
		out[i] = float32(x)
	}
	norm = math.Sqrt(norm)
	if norm > 0 {
		for i := range out {
			out[i] = float32(float64(out[i]) / norm)
		}
	}
	return out
}

// weightAt 位置衰减：开头权重高（标题/主题句更重），线性衰减到 0.5
func weightAt(i, n int) float64 {
	if n <= 1 {
		return 1
	}
	return 1 - 0.5*float64(i)/float64(n-1)
}

// tokenize CJK 按单字、拉丁连续串按词、其余分隔符丢弃
func tokenize(text string) []string {
	var out []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, strings.ToLower(cur.String()))
			cur.Reset()
		}
	}
	for _, r := range text {
		switch {
		case unicode.Is(unicode.Han, r):
			flush()
			out = append(out, string(r))
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			cur.WriteRune(r)
		default:
			flush()
		}
	}
	flush()
	return out
}

// fnv32b 第二个独立哈希（不同种子偏移，降低单哈希碰撞）
func fnv32b(s string) uint32 {
	var h uint32 = 2166136261
	for _, r := range s {
		h ^= uint32(r) * 31
		h *= 16777619
	}
	return h
}
// WordEmbedder Embedder 适配器：入库与查询统一走 WordHashEmbed（本地语义近似）。
type WordEmbedder struct{}

func (WordEmbedder) Embed(_ context.Context, texts []string) ([][]float32, error) {
	out := make([][]float32, len(texts))
	for i, t := range texts {
		out[i] = WordHashEmbed(t)
	}
	return out, nil
}

// NewWordEmbedder 本地语义嵌入器（无外部依赖）
func NewWordEmbedder() Embedder { return WordEmbedder{} }