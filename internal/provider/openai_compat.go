package provider

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// ChatRequest 内部统一请求（wire 无关）
type ChatRequest struct {
	Model    string
	Messages []ChatMessage
	Tools    []ToolDef
	Stream   bool
	// ReasoningEffort 可选推理力度（minimal/low/medium/high/max）；空 = 不发送（零开销）
	ReasoningEffort string
}

// ChatMessage 统一消息
type ChatMessage struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`
	ToolCalls  []WireToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

// WireToolCall openai wire 的 tool_calls
type WireToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

// ToolDef 工具定义（function calling）
type ToolDef struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Parameters  interface{} `json:"parameters"`
}

// StreamEvent 统一流事件（内部事件族，ADR-0002）
type StreamEvent struct {
	Type      string // text_delta | tool_call_start | tool_call_delta | tool_call_end | usage | done | error
	TextDelta string
	ToolCall  *WireToolCall
	Usage     *TokenUsage
	Err       error
}

// TokenUsage 用量
type TokenUsage struct {
	Input     int `json:"input"`
	Output    int `json:"output"`
	Reasoning int `json:"reasoning"`
	Cached    int `json:"cached"`
}

// OpenAICompatClient openai-compat wire 客户端（DeepSeek/GLM/Kimi/...）
type OpenAICompatClient struct {
	BaseURL string
	APIKey  string
	HTTP    *http.Client
}

func NewOpenAICompatClient(baseURL, apiKey string) *OpenAICompatClient {
	return &OpenAICompatClient{
		BaseURL: strings.TrimRight(baseURL, "/"),
		APIKey:  apiKey,
		HTTP:    &http.Client{Timeout: 5 * time.Minute},
	}
}

// chatRequest openai wire 请求体
type chatRequest struct {
	Model    string        `json:"model"`
	Messages []ChatMessage `json:"messages"`
	Tools    []ToolDef     `json:"tools,omitempty"`
	Stream   bool          `json:"stream"`
	StreamOptions *streamOptions `json:"stream_options,omitempty"`
	ReasoningEffort string       `json:"reasoning_effort,omitempty"`
}

type streamOptions struct {
	IncludeUsage bool `json:"include_usage"`
}

// chatChunk openai wire SSE chunk
type chatChunk struct {
	ID      string `json:"id"`
	Choices []struct {
		Delta struct {
			Content   string         `json:"content"`
			ToolCalls []struct {
				Index    int    `json:"index"`
				ID       string `json:"id"`
				Type     string `json:"type"`
				Function struct {
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
				} `json:"function"`
			} `json:"tool_calls,omitempty"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage *struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		CompletionTokensDetails *struct {
			ReasoningTokens int `json:"reasoning_tokens"`
		} `json:"completion_tokens_details"`
		PromptTokensDetails *struct {
			CachedTokens int `json:"cached_tokens"`
		} `json:"prompt_tokens_details"`
	} `json:"usage"`
}

// StreamChat 流式对话：把 openai wire SSE 翻译成统一 StreamEvent 流
func (c *OpenAICompatClient) StreamChat(ctx context.Context, req ChatRequest, onEvent func(StreamEvent) error) (*TokenUsage, error) {
	wireReq := chatRequest{
		Model:    req.Model,
		Messages: req.Messages,
		Tools:    req.Tools,
		Stream:   true,
		StreamOptions: &streamOptions{IncludeUsage: true},
		ReasoningEffort: req.ReasoningEffort,
	}
	body, err := json.Marshal(wireReq)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.APIKey)
	httpReq.Header.Set("Accept", "text/event-stream")

	resp, err := c.HTTP.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("provider http: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		part, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("provider %d: %s", resp.StatusCode, string(part))
	}

	// SSE 解析
	var finalUsage *TokenUsage
	toolAcc := map[int]*WireToolCall{}
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			break
		}
		var cc chatChunk
		if err := json.Unmarshal([]byte(data), &cc); err != nil {
			continue
		}
		for _, ch := range cc.Choices {
			d := ch.Delta
			if d.Content != "" {
				if err := onEvent(StreamEvent{Type: "text_delta", TextDelta: d.Content}); err != nil {
					return finalUsage, err
				}
			}
			for _, tc := range d.ToolCalls {
				acc, ok := toolAcc[tc.Index]
				if !ok {
					acc = &WireToolCall{ID: tc.ID, Type: "function"}
					acc.Function.Name = tc.Function.Name
					toolAcc[tc.Index] = acc
					_ = onEvent(StreamEvent{Type: "tool_call_start", ToolCall: acc})
				} else {
					if tc.ID != "" {
						acc.ID = tc.ID
					}
					if tc.Function.Name != "" {
						acc.Function.Name += tc.Function.Name
					}
				}
				if tc.Function.Arguments != "" {
					acc.Function.Arguments += tc.Function.Arguments
					_ = onEvent(StreamEvent{Type: "tool_call_delta", ToolCall: acc})
				}
			}
			if ch.FinishReason == "tool_calls" {
				for _, acc := range toolAcc {
					_ = onEvent(StreamEvent{Type: "tool_call_end", ToolCall: acc})
				}
			}
		}
		if cc.Usage != nil {
			u := &TokenUsage{Input: cc.Usage.PromptTokens, Output: cc.Usage.CompletionTokens}
			if cc.Usage.CompletionTokensDetails != nil {
				u.Reasoning = cc.Usage.CompletionTokensDetails.ReasoningTokens
			}
			if cc.Usage.PromptTokensDetails != nil {
				u.Cached = cc.Usage.PromptTokensDetails.CachedTokens
			}
			finalUsage = u
			_ = onEvent(StreamEvent{Type: "usage", Usage: u})
		}
	}
	if err := sc.Err(); err != nil {
		return finalUsage, fmt.Errorf("sse read: %w", err)
	}
	_ = onEvent(StreamEvent{Type: "done"})
	return finalUsage, nil
}