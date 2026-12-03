// Package export 会话导出：tab 会话 → Markdown 文档。
package export

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hj/nex-a-promax/internal/agent"
)

// Render 把一条会话消息渲染为 markdown 片段
func renderMsg(sb *strings.Builder, m agent.Message) {
	who := string(m.Role)
	if m.Model != "" {
		who += " (" + m.Model + ")"
	}
	fmt.Fprintf(sb, "### %s · %s\n\n", who, m.CreatedAt.Format("2006-01-02 15:04:05"))
	if m.Content != "" {
		sb.WriteString(m.Content)
		_sbNL(sb)
	}
	for _, tc := range m.ToolCalls {
		input := tc.Input
		if len(input) > 300 {
			input = input[:300] + " …"
		}
		fmt.Fprintf(sb, "\n> 🔧 `tool: %s` `%s`\n", tc.Name, input)
	}
	sb.WriteString("\n")
}

// _sbNL 收尾换行 helper
func _sbNL(sb *strings.Builder) { sb.WriteString("\n\n") }

// Export 把会话写成 dataDir/exports/<tabID>-<ts>.md，返回绝对路径。
// messages 由调用方（app 层）经 Session 取出，保持包依赖单一。
func Export(dataDir, tabID string, msgs []agent.Message, model string) (string, error) {
	dir := filepath.Join(dataDir, "exports")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "# Nex-A-Promax 会话导出 · %s\n\n", tabID)
	fmt.Fprintf(&sb, "- 导出时间: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	if model != "" {
		fmt.Fprintf(&sb, "- 模型: %s\n", model)
	}
	inTok, outTok := 0, 0
	turns := 0
	for _, m := range msgs {
		inTok += m.Tokens.Input
		outTok += m.Tokens.Output
		if m.Role == agent.RoleUser {
			turns++
		}
	}
	fmt.Fprintf(&sb, "- 轮次: %d · tokens: in=%d out=%d\n\n---\n\n", turns, inTok, outTok)
	for _, m := range msgs {
		renderMsg(&sb, m)
	}
	out := filepath.Join(dir, fmt.Sprintf("%s-%s.md", tabID, time.Now().Format("20060102-150405")))
	if err := os.WriteFile(out, []byte(sb.String()), 0o644); err != nil {
		return "", err
	}
	return out, nil
}
