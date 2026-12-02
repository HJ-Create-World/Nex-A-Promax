package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// translateText 工具实现：{"text": "...", "target_lang": "English"}
func (l *Loop) translateText(input string) (string, error) {
	var req struct {
		Text       string `json:"text"`
		TargetLang string `json:"target_lang"`
	}
	if err := json.Unmarshal([]byte(input), &req); err != nil {
		return "", fmt.Errorf("translate_text args: %w", err)
	}
	if strings.TrimSpace(req.Text) == "" {
		return "", fmt.Errorf("translate_text: text required")
	}
	if l.TT == nil {
		return "translator not configured", nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	out, err := l.TT.Translate(ctx, req.Text, req.TargetLang)
	if err != nil {
		return "", err
	}
	return out, nil
}
