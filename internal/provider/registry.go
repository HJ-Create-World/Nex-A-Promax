// Package provider 实现模型接入层。
// 基座：anthropic wire（ADR-0002）；openai-compat 层把 DeepSeek/GLM/Kimi 等翻译到同一事件模型。
// M0 首发：DeepSeek + GLM（openai-compat wire），BYOK 密钥经 keyring 存储。
package provider

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
)

// WireType 协议类型
type WireType string

const (
	WireAnthropic   WireType = "anthropic"
	WireOpenAICompat WireType = "openai-compat"
)

// ProviderConfig 一个模型渠道配置（BYOK：key 不落配置文件，走 keyring）
type ProviderConfig struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Wire     WireType `json:"wire"`
	BaseURL  string   `json:"baseUrl"`
	Model    string   `json:"model"`
	APIKeyEnv string  `json:"-"`
}

// Registry 渠道注册表（本地配置 + keyring 凭据）
type Registry struct {
	mu        sync.Mutex
	providers map[string]ProviderConfig
	defaultID string
}

func NewRegistry() *Registry {
	return &Registry{providers: map[string]ProviderConfig{}}
}

// Register 注册渠道
func (r *Registry) Register(c ProviderConfig) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.providers[c.ID] = c
	if r.defaultID == "" {
		r.defaultID = c.ID
	}
}

// Get 取渠道
func (r *Registry) Get(id string) (ProviderConfig, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.providers[id]
	if !ok {
		return ProviderConfig{}, fmt.Errorf("provider not found: %s", id)
	}
	return c, nil
}

// Default 默认渠道
func (r *Registry) Default() (ProviderConfig, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.defaultID == "" {
		return ProviderConfig{}, fmt.Errorf("no provider registered")
	}
	return r.providers[r.defaultID], nil
}

// SetDefaultForTab 设置会话默认模型（原版 SetDefaultModel 语义，M0 简化为全局）
func (r *Registry) SetDefaultForTab(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.providers[id]; !ok {
		return fmt.Errorf("provider not found: %s", id)
	}
	r.defaultID = id
	return nil
}

// List 列出全部渠道
func (r *Registry) List() []ProviderConfig {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]ProviderConfig, 0, len(r.providers))
	for _, c := range r.providers {
		out = append(out, c)
	}
	return out
}

// Upsert 新增或更新自定义渠道（Go 侧强校验）
func (r *Registry) Upsert(c ProviderConfig) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if c.ID == "" {
		return fmt.Errorf("provider id required")
	}
	if c.Wire != WireOpenAICompat {
		return fmt.Errorf("unsupported wire (only openai-compat implemented): %s", c.Wire)
	}
	if !strings.HasPrefix(c.BaseURL, "http://") && !strings.HasPrefix(c.BaseURL, "https://") {
		return fmt.Errorf("baseUrl must be http(s), got: %s", c.BaseURL)
	}
	if c.Model == "" {
		return fmt.Errorf("model required")
	}
	if c.Name == "" {
		c.Name = c.ID
	}
	r.providers[c.ID] = c
	if r.defaultID == "" {
		r.defaultID = c.ID
	}
	return nil
}

// Delete 删除渠道（预置渠道不允许删）
func (r *Registry) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, p := range BuiltinPresets {
		if p.ID == id {
			return fmt.Errorf("builtin provider %s cannot be deleted", id)
		}
	}
	if _, ok := r.providers[id]; !ok {
		return fmt.Errorf("provider not found: %s", id)
	}
	delete(r.providers, id)
	if r.defaultID == id {
		r.defaultID = ""
		for pid := range r.providers {
			r.defaultID = pid
			break
		}
	}
	return nil
}

// SaveTo 持久化自定义渠道到 JSON（仅 custom，key 在 keyring 不落盘）
func (r *Registry) SaveTo(path string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	builtin := map[string]bool{}
	for _, p := range BuiltinPresets {
		builtin[p.ID] = true
	}
	customs := make([]ProviderConfig, 0)
	for _, c := range r.providers {
		if !builtin[c.ID] {
			customs = append(customs, c)
		}
	}
	def := r.defaultID
	b, err := json.MarshalIndent(map[string]any{"customs": customs, "default": def}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}

// LoadFrom 启动时恢复自定义渠道
func (r *Registry) LoadFrom(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil // 无文件首启，不算错
	}
	var m struct {
		Customs []ProviderConfig `json:"customs"`
		Default string           `json:"default"`
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return fmt.Errorf("providers.json parse: %w", err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, c := range m.Customs {
		r.providers[c.ID] = c
	}
	if m.Default != "" {
		if _, ok := r.providers[m.Default]; ok {
			r.defaultID = m.Default
		}
	}
	return nil
}

// BuiltinPresets 预置渠道定义（key 由用户 BYOK 输入，经 keyring 存取）
var BuiltinPresets = []ProviderConfig{
	{ID: "deepseek", Name: "DeepSeek", Wire: WireOpenAICompat, BaseURL: "https://api.deepseek.com/v1", Model: "deepseek-chat"},
	{ID: "deepseek-reasoner", Name: "DeepSeek Reasoner", Wire: WireOpenAICompat, BaseURL: "https://api.deepseek.com/v1", Model: "deepseek-reasoner"},
	{ID: "glm", Name: "GLM (ZAI)", Wire: WireOpenAICompat, BaseURL: "https://open.bigmodel.cn/api/paas/v4", Model: "glm-4.7"},
	{ID: "kimi", Name: "Kimi (Moonshot)", Wire: WireOpenAICompat, BaseURL: "https://api.moonshot.cn/v1", Model: "kimi-k2.5"},
	{ID: "qwen", Name: "Qwen (DashScope)", Wire: WireOpenAICompat, BaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1", Model: "qwen3-max"},
}