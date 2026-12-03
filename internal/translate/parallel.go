// F4.6 术语表 + 多模型并译：TranslateWithGlossary 注入术语约束；
// TranslateParallel 多渠道并发并译（任一成功即返回，全失败返回聚合错误）。
package translate

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/hj/nex-a-promax/internal/provider"
)

// Glossary 术语表：src → dst 强制译法。注入 system prompt 约束模型用词。
type Glossary map[string]string

// glossaryPrompt 渲染术语约束段（空表返回空串）
func glossaryPrompt(g Glossary) string {
	if len(g) == 0 {
		return ""
	}
	// 稳定排序（测试断言可复现）
	srcs := make([]string, 0, len(g))
	for k := range g {
		srcs = append(srcs, k)
	}
	sort.Strings(srcs)
	var b strings.Builder
	b.WriteString("\nGlossary (MANDATORY translations):")
	for _, s := range srcs {
		b.WriteString("\n- " + s + " => " + g[s])
	}
	return b.String()
}

// TranslateWithGlossary 带术语表翻译（单渠道）
func (t *Translator) TranslateWithGlossary(ctx context.Context, text, targetLang string, g Glossary) (string, error) {
	if len(g) > 0 {
		ctx = WithGlossary(ctx, g)
	}
	return t.Translate(ctx, text, targetLang)
}

// glossaryKey context 携带术语表到 Translate 内部（避免改 Translate 签名破坏既有调用）
type glossaryKeyType struct{}

var glossaryKey glossaryKeyType = struct{}{}

// WithGlossary ctx 注入术语表
func WithGlossary(ctx context.Context, g Glossary) context.Context {
	return context.WithValue(ctx, glossaryKey, g)
}

// ParallelResult 一个渠道的并译结果
type ParallelResult struct {
	ProviderID string
	Text       string
	Err        string
}

// TranslateParallel 多模型并译：对候选渠道（ids 空 = 全部有 key 的渠道）并发调用，
// 返回按渠道名排序的全部结果（成功与失败并列，由调用方挑选）。
func (t *Translator) TranslateParallel(ctx context.Context, text, targetLang string, ids []string, g Glossary) []ParallelResult {
	if t.Registry == nil || t.Keys == nil {
		return []ParallelResult{{Err: "translator not configured"}}
	}
	// 候选渠道：显式 ids，否则全部配置了 key 的
	var candidates []provider.ProviderConfig
	if len(ids) > 0 {
		for _, id := range ids {
			if pc, err := t.Registry.Get(id); err == nil {
				candidates = append(candidates, pc)
			}
		}
	} else {
		for _, pc := range t.Registry.List() {
			if _, err := t.Keys.Get(pc.ID); err == nil {
				candidates = append(candidates, pc)
			}
		}
	}
	results := make([]ParallelResult, len(candidates))
	var wg sync.WaitGroup
	for i, pc := range candidates {
		wg.Add(1)
		go func(i int, pc provider.ProviderConfig) {
			defer wg.Done()
			out, err := t.translateWith(ctx, pc, text, targetLang, g)
			r := ParallelResult{ProviderID: pc.ID}
			if err != nil {
				r.Err = err.Error()
			} else {
				r.Text = out
			}
			results[i] = r
		}(i, pc)
	}
	wg.Wait()
	return results
}

// FirstSuccess 并译结果里取第一条成功译文（全失败返回聚合错误）
func FirstSuccess(rs []ParallelResult) (string, error) {
	var errs []string
	for _, r := range rs {
		if r.Err == "" && r.Text != "" {
			return r.Text, nil
		}
		if r.Err != "" {
			errs = append(errs, r.ProviderID+": "+r.Err)
		}
	}
	if len(errs) == 0 {
		return "", fmt.Errorf("no results")
	}
	return "", fmt.Errorf("all providers failed: %s", strings.Join(errs, "; "))
}