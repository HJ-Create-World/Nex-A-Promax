package agent

import (
	"strings"
)

// memoryContext 关键词召回记忆，拼成注入块（空召回返回空串）
func (l *Loop) memoryContext(userText string) string {
	if l.Memory == nil {
		return ""
	}
	kws := keywordsOf(userText)
	if len(kws) == 0 {
		return ""
	}
	hits := l.Memory.Recall(kws, 5)
	if len(hits) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("Relevant long-term memory (may help):\n")
	for _, h := range hits {
		sb.WriteString("- [" + string(h.Layer) + "/" + h.Section + "] " + h.Text + "\n")
	}
	return sb.String()
}

// keywordsOf 简易分词：按空白与常见中英标点切，取长度>=2 的词元
func keywordsOf(text string) []string {
	var sb strings.Builder
	for _, r := range text {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			sb.WriteRune(r)
		case r >= 0x4e00 && r <= 0x9fff: // CJK 统一表意文字：保留单字参与匹配
			sb.WriteRune(r)
		default:
			sb.WriteRune(' ')
		}
	}
	fields := strings.Fields(sb.String())
	var out []string
	for _, w := range fields {
		if len([]rune(w)) >= 2 {
			out = append(out, w)
		}
	}
	return out
}
