package kb

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// HTTPEmbedder openai-compat /embeddings 端点客户端（DeepSeek/GLM/本地 ollama 等兼容服务）
type HTTPEmbedder struct {
	BaseURL string // 如 https://api.deepseek.com（自动拼 /embeddings）
	Model   string // 如 text-embedding-v3 / bge-m3
	APIKey  string
	HTTP    *http.Client
}

// NewHTTPEmbedder baseURL/model/key；http 超时 60s
func NewHTTPEmbedder(baseURL, model, apiKey string) *HTTPEmbedder {
	return &HTTPEmbedder{
		BaseURL: strings.TrimRight(baseURL, "/"),
		Model:   model,
		APIKey:  apiKey,
		HTTP:    &http.Client{Timeout: 60 * time.Second},
	}
}

type embedRequest struct {
	Model string      `json:"model"`
	Input interface{} `json:"input"`
}

type embedResponse struct {
	Data []struct {
		Index     int       `json:"index"`
		Embedding []float32 `json:"embedding"`
	} `json:"data"`
	Err *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error,omitempty"`
}

// Embed 批量向量化（服务端批处理，失败返回 error；调用方可 fallback HashEmbed）
func (e *HTTPEmbedder) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}
	body, _ := json.Marshal(embedRequest{Model: e.Model, Input: texts})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.BaseURL+"/embeddings", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if e.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+e.APIKey)
	}
	resp, err := e.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var er embedResponse
	if err := json.NewDecoder(resp.Body).Decode(&er); err != nil {
		return nil, fmt.Errorf("decode embeddings (status %d): %w", resp.StatusCode, err)
	}
	if er.Err != nil {
		return nil, fmt.Errorf("embeddings api: %s", er.Err.Message)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("embeddings status %d", resp.StatusCode)
	}
	out := make([][]float32, len(texts))
	for _, d := range er.Data {
		if d.Index < 0 || d.Index >= len(out) {
			continue
		}
		out[d.Index] = d.Embedding
	}
	for i := range out {
		if out[i] == nil {
			return nil, fmt.Errorf("embeddings missing index %d", i)
		}
	}
	return out, nil
}

// FallbackEmbedder 主向量化失败时降级到 HashEmbed
type FallbackEmbedder struct {
	Primary Embedder
}

// Embed 先试 Primary，出错全量降级 HashEmbed（保证入库不因网络失败中断）
func (f FallbackEmbedder) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	if f.Primary != nil {
		vs, err := f.Primary.Embed(ctx, texts)
		if err == nil {
			return vs, nil
		}
	}
	out := make([][]float32, len(texts))
	for i, t := range texts {
		out[i] = HashEmbed(t)
	}
	return out, nil
}
