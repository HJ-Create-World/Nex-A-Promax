package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/hj/nex-a-promax/internal/translate"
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

// translateParallel 并译工具：{"text":"...","target_lang":"中文","providers":["p1","p2"],"glossary":{"bug":"缺陷"}}
// 输出按渠道分块的成功/失败清单 + FirstSuccess 推荐译文。
func (l *Loop) translateParallel(input string) (string, error) {
	var req struct {
		Text       string            `json:"text"`
		TargetLang string            `json:"target_lang"`
		Providers  []string          `json:"providers"`
		Glossary   map[string]string `json:"glossary"`
	}
	if err := json.Unmarshal([]byte(input), &req); err != nil {
		return "", fmt.Errorf("translate_parallel args: %w", err)
	}
	if strings.TrimSpace(req.Text) == "" {
		return "", fmt.Errorf("translate_parallel: text required")
	}
	if l.TT == nil {
		return "translator not configured", nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	var g translate.Glossary
	if len(req.Glossary) > 0 {
		g = translate.Glossary(req.Glossary)
	}
	rs := l.TT.TranslateParallel(ctx, req.Text, req.TargetLang, req.Providers, g)
	var b strings.Builder
	b.WriteString("Parallel translation results:\n")
	for _, r := range rs {
		if r.Err != "" {
			b.WriteString("- " + r.ProviderID + ": FAILED (" + r.Err + ")\n")
		} else {
			b.WriteString("- " + r.ProviderID + ": " + r.Text + "\n")
		}
	}
	if out, err := translate.FirstSuccess(rs); err == nil {
		b.WriteString("\nRecommended (first success):\n" + out)
	} else {
		b.WriteString("\nNo provider succeeded: " + err.Error())
	}
	return b.String(), nil
}
