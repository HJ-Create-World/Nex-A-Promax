package agent

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hj/nex-a-promax/internal/memory"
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

// proposeMemory F2.4：agent 提交记忆修订（待用户审批后生效，不直接写 MEMORY.md）
func (l *Loop) proposeMemory(input string) (string, error) {
	if l.Memory == nil {
		return "", fmt.Errorf("memory not configured")
	}
	var args struct {
		Op      string `json:"op"`
		Layer   string `json:"layer"`
		Section string `json:"section"`
		Text    string `json:"text"`
	}
	if err := json.Unmarshal([]byte(input), &args); err != nil {
		return "", err
	}
	op := memory.Op(args.Op)
	if op != memory.OpAdd && op != memory.OpDel {
		return "", fmt.Errorf("op must be add or del")
	}
	layer := memory.Layer(args.Layer)
	if layer != memory.Global && layer != memory.Project {
		return "", fmt.Errorf("layer must be global or project")
	}
	rev, err := l.Memory.Propose(layer, op, args.Section, args.Text)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("memory revision %s proposed (%s %s [%s]): %s — waiting for user approval", rev.ID, rev.Op, rev.Layer, rev.Section, rev.Text), nil
}