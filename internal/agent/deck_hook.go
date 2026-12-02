package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/hj/nex-a-promax/internal/deck"
)

// makeDeck make_pptx 工具：标题 + 要点生成 .pptx 到 deckOutDir
func (l *Loop) makeDeck(_ context.Context, input string) (string, error) {
	if l.DeckOutDir == "" {
		return "", fmt.Errorf("deck output not configured")
	}
	var req struct {
		Title    string   `json:"title"`
		Bullets  []string `json:"bullets"`
		Filename string   `json:"filename"`
	}
	if err := json.Unmarshal([]byte(input), &req); err != nil {
		return "", fmt.Errorf("bad input: %w", err)
	}
	if strings.TrimSpace(req.Title) == "" {
		return "", fmt.Errorf("title required")
	}
	if len(req.Bullets) == 0 {
		return "", fmt.Errorf("bullets required")
	}
	name := strings.TrimSpace(req.Filename)
	if name == "" {
		name = "deck"
	}
	name = strings.TrimSuffix(name, ".pptx") + ".pptx"
	// 文件名安全化：只留字母数字下划线中划线（含 CJK）
	var safe strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9',
			r == '_', r == '-', r == '.', unicode.IsLetter(r):
			safe.WriteRune(r)
		case r == ' ':
			safe.WriteRune('-')
		}
	}
	fn := safe.String()
	if fn == ".pptx" || fn == "" {
		return "", fmt.Errorf("invalid filename")
	}
	p := filepath.Join(l.DeckOutDir, fn)
	d := deck.NewDeck()
	d.Add(req.Title, req.Bullets...)
	if err := d.Save(p); err != nil {
		return "", err
	}
	st, err := os.Stat(p)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("pptx written: %s (%d bytes, 1 slide, %d bullets)", filepath.Base(p), st.Size(), len(req.Bullets)), nil
}
