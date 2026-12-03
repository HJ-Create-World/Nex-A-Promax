// Package feishubot 飞书 Bot 接入（M4）：
// 事件订阅回调服务 + 开放 API 回复。纯 Go，无 SDK 依赖。
// 配置：AppID/AppSecret（tenant_access_token 自动缓存续期）；Runner 处理消息文本并返回回复。
package feishubot

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Config Bot 配置
type Config struct {
	AppID     string
	AppSecret string
	// Domain 默认 https://open.feishu.cn（可指 mock 服务器测试）
	Domain string
	// AllowChats 会话白名单（安全：仅这些 chat_id 触发 runner）。
	// 空 = 拒绝所有消息（fail-closed）； "*" = 全放行（显式信任全部会话）。
	AllowChats []string
}

// Runner 消息处理器（如 agent loop）
type Runner func(ctx context.Context, chatID, text string) (string, error)

// Bot 飞书 Bot
type Bot struct {
	cfg    Config
	runner Runner
	http   *http.Client

	allowSet map[string]bool

	mu      sync.Mutex
	token   string
	tokenAt time.Time
}

// NewBot 创建；domain 为空取官方域名
func NewBot(cfg Config, runner Runner) *Bot {
	if cfg.Domain == "" {
		cfg.Domain = "https://open.feishu.cn"
	}
	cfg.Domain = strings.TrimRight(cfg.Domain, "/")
	allow := map[string]bool{}
	for _, id := range cfg.AllowChats {
		allow[id] = true
	}
	return &Bot{cfg: cfg, runner: runner, http: &http.Client{Timeout: 60 * time.Second}, allowSet: allow}
}

// ---- 事件回调 ----

// eventEnvelope 飞书事件回调 v2 外层
type eventEnvelope struct {
	// URL 验证
	Challenge string `json:"challenge"`
	Type      string `json:"type"`
	Header    struct {
		EventType string `json:"event_type"`
	} `json:"header"`
	Event struct {
		Message struct {
			ChatID   string `json:"chat_id"`
			Type     string `json:"message_type"`
			Content  string `json:"content"`
		} `json:"message"`
	} `json:"event"`
}

// allowed 白名单判定：空表 fail-closed 拒绝；"*" 全放行。
func (b *Bot) allowed(chatID string) bool {
	if len(b.allowSet) == 0 {
		return false
	}
	return b.allowSet[chatID] || b.allowSet["*"]
}

// ServeHTTP 实现 http.Handler：/callback 挂这个即可。
// 处理 url 验证（challenge 回显）与 im.message.receive_v1（文本消息 → runner → 回复）。
func (b *Bot) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	var env eventEnvelope
	if err := json.NewDecoder(req.Body).Decode(&env); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	// URL 验证挑战
	if env.Type == "url_verification" && env.Challenge != "" {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"challenge": env.Challenge})
		return
	}
	// 消息事件
	if env.Header.EventType != "im.message.receive_v1" {
		w.WriteHeader(http.StatusOK)
		return
	}
	chatID := env.Event.Message.ChatID
	text := extractText(env.Event.Message.Content)
	// 安全红线：会话白名单（空 = 拒绝；fail-closed）
	if !b.allowed(chatID) {
		w.WriteHeader(http.StatusOK)
		return
	}
	// 立即 200（飞书要求快速 ACK），处理异步
	w.WriteHeader(http.StatusOK)
	if chatID == "" || text == "" || b.runner == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		reply, err := b.runner(ctx, chatID, text)
		if err != nil {
			reply = "[error] " + err.Error()
		}
		_ = b.Reply(ctx, chatID, reply)
	}()
}

// extractText 飞书 text 消息 content 是 {"text":"..."} JSON
func extractText(content string) string {
	content = strings.TrimSpace(content)
	if content == "" {
		return ""
	}
	var m struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal([]byte(content), &m); err != nil {
		return ""
	}
	return strings.TrimSpace(m.Text)
}

// ---- 开放 API ----

// 飞书 token API 是扁平结构：{"code":0,"tenant_access_token":"...","expire":7200}
type tokenResp struct {
	Code              int    `json:"code"`
	Msg               string `json:"msg"`
	TenantAccessToken string `json:"tenant_access_token"`
	Expire            int    `json:"expire"`
}

// tenantToken 取/缓存 tenant_access_token（提前 5 分钟续期）
func (b *Bot) tenantToken(ctx context.Context) (string, error) {
	b.mu.Lock()
	if b.token != "" && time.Since(b.tokenAt) < time.Duration(25*time.Minute) {
		t := b.token
		b.mu.Unlock()
		return t, nil
	}
	b.mu.Unlock()

	body, _ := json.Marshal(map[string]string{
		"app_id": b.cfg.AppID, "app_secret": b.cfg.AppSecret,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.cfg.Domain+"/open-apis/auth/v3/tenant_access_token/internal", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	resp, err := b.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var tr tokenResp
	if err := json.NewDecoder(resp.Body).Decode(&tr); err != nil {
		return "", fmt.Errorf("token decode: %w", err)
	}
	if tr.Code != 0 || tr.TenantAccessToken == "" {
		return "", fmt.Errorf("token api: code=%d msg=%s", tr.Code, tr.Msg)
	}
	b.mu.Lock()
	b.token = tr.TenantAccessToken
	b.tokenAt = time.Now()
	b.mu.Unlock()
	return b.token, nil
}

// Reply 发文本消息到会话
func (b *Bot) Reply(ctx context.Context, chatID, text string) error {
	tok, err := b.tenantToken(ctx)
	if err != nil {
		return err
	}
	payload := map[string]any{
		"receive_id": chatID,
		"msg_type":   "text",
		"content":    fmt.Sprintf(`{"text":%s}`, mustJSON(text)),
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		b.cfg.Domain+"/open-apis/im/v1/messages?receive_id_type=chat_id", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	resp, err := b.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var out struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return err
	}
	if out.Code != 0 {
		return fmt.Errorf("send api: code=%d msg=%s", out.Code, out.Msg)
	}
	return nil
}

func mustJSON(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
