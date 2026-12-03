// Package translate 翻译工具（M3-W3）：复用 provider 注册表的 BYOK 渠道做单轮翻译。
// 非交互：内部调用 StreamChat 收 text_delta 拼全文；失败返回 error 由调用方决定降级。
package translate

import (
	"context"
	"fmt"
	"strings"

	"github.com/hj/nex-a-promax/internal/provider"
)

// Translator 翻译器
type Translator struct {
	Registry *provider.Registry
	Keys     provider.KeyStore
	// MaxChars 单次翻译上限（超长截断提示）
	MaxChars int
}

// NewTranslator registry+keys 必备
func NewTranslator(reg *provider.Registry, keys provider.KeyStore) *Translator {
	return &Translator{Registry: reg, Keys: keys, MaxChars: 20000}
}

// Translate text → targetLang（如 "English" / "中文"）。返回译文。
func (t *Translator) Translate(ctx context.Context, text, targetLang string) (string, error) {
	if t.Registry == nil || t.Keys == nil {
		return "", fmt.Errorf("translator not configured")
	}
	if strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("empty text")
	}
	if strings.TrimSpace(targetLang) == "" {
		targetLang = "English"
	}
	if len([]rune(text)) > t.MaxChars {
		text = string([]rune(text)[:t.MaxChars]) + "\n[truncated]"
	}
	pc, err := t.Registry.Default()
	if err != nil {
		return "", err
	}
	return t.translateWith(ctx, pc, text, targetLang, nil)
}

// translateWith 指定渠道翻译（并行/单渠道共用）。glossary 非 nil 时注入约束。
func (t *Translator) translateWith(ctx context.Context, pc provider.ProviderConfig, text, targetLang string, g Glossary) (string, error) {
	key, err := t.Keys.Get(pc.ID)
	if err != nil {
		return "", fmt.Errorf("no key for %s: %w", pc.ID, err)
	}
	client := provider.NewOpenAICompatClient(pc.BaseURL, key)
	sys := "You are a translation engine. Translate the user text into " + targetLang + ". Output ONLY the translation, no explanations, keep formatting."
	if g != nil && len(g) > 0 {
		sys += glossaryPrompt(g)
	} else if gv, ok := ctx.Value(glossaryKey).(Glossary); ok && len(gv) > 0 {
		sys += glossaryPrompt(gv)
	}
	var out strings.Builder
	_, err = client.StreamChat(ctx, provider.ChatRequest{
		Model: pc.Model,
		Messages: []provider.ChatMessage{
			{Role: "system", Content: sys},
			{Role: "user", Content: text},
		},
	}, func(ev provider.StreamEvent) error {
		if ev.Type == "text_delta" {
			out.WriteString(ev.TextDelta)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out.String()), nil
}
