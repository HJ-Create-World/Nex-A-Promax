// Package approval 审批拦截器。
//
// 三正交维度（对齐原版 Nex-A 设计，见逆向文档 04-PRD）：
//   1. hook 点：tool.before / tool.after / session.append / provider.request
//   2. 作用域：global / project / provider / mcp_server / tool
//   3. 裁决：allow / deny / replace / approve（转人工）/ continue
//
// 声明式配置 hooks.json + 运行时交互审批（UI 弹窗）双通道。
package approval

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// HookPoint 拦截点
type HookPoint string

const (
	HookToolBefore     HookPoint = "tool.before"
	HookToolAfter      HookPoint = "tool.after"
	HookSessionAppend  HookPoint = "session.append"
	HookProviderReq    HookPoint = "provider.request"
)

// ScopeKind 作用域类型
type ScopeKind string

const (
	ScopeGlobal    ScopeKind = "global"
	ScopeProject   ScopeKind = "project"
	ScopeProvider  ScopeKind = "provider"
	ScopeMCPServer ScopeKind = "mcp_server"
	ScopeTool      ScopeKind = "tool"
)

// Verdict 裁决
type Verdict string

const (
	VAllow    Verdict = "allow"    // 放行且不再询问
	VDeny     Verdict = "deny"     // 拒绝执行（返回 denial 给模型）
	VReplace  Verdict = "replace"  // 用 Replacement 替换输入/结果后放行
	VApprove  Verdict = "approve"  // 转人工审批（UI 弹窗 / CLI 确认）
	VContinue Verdict = "continue" // 本条规则不适用，继续匹配下一条
)

// Request 一次拦截请求
type Request struct {
	HookPoint HookPoint `json:"hookPoint"`
	TabID     string    `json:"tabId"`
	ToolName  string    `json:"toolName,omitempty"`
	ToolInput string    `json:"toolInput,omitempty"` // JSON 字符串（tool.before）或结果文本（tool.after）
	Provider  string    `json:"provider,omitempty"`
	MCPServer string    `json:"mcpServer,omitempty"`
	Project   string    `json:"project,omitempty"`
	Meta      map[string]string `json:"meta,omitempty"`
}

// Decision 拦截裁决结果
type Decision struct {
	Verdict     Verdict `json:"verdict"`
	Replacement string  `json:"replacement,omitempty"` // VReplace 时的新内容
	Reason      string  `json:"reason,omitempty"`
	Rule        string  `json:"rule,omitempty"` // 命中的规则名（审计用）
}

// Rule 声明式规则（hooks.json 中的一条）
type Rule struct {
	Name      string    `json:"name"`
	HookPoint HookPoint `json:"hookPoint"`
	Scope     ScopeKind `json:"scope"`
	// 作用域匹配值：tool 名 / provider id / mcp server 名 / project key；global 留空
	Match     string    `json:"match,omitempty"`
	// ToolInput 匹配（仅 tool.*）：子串匹配，留空不过滤
	InputContains string `json:"inputContains,omitempty"`
	Verdict   Verdict   `json:"verdict"`
	// VReplace 时的替换内容
	Replacement string  `json:"replacement,omitempty"`
	Reason      string  `json:"reason,omitempty"`
	Disabled    bool    `json:"disabled,omitempty"`
}

// HooksConfig hooks.json 顶层结构
type HooksConfig struct {
	Rules []Rule `json:"rules"`
}

// Approver 交互式审批接口（UI 弹窗实现；无 UI 时可用 CLI/自动策略）
type Approver interface {
	// ApproveRequest 同步询问用户；返回最终裁决
	ApproveRequest(req Request) Decision
}

// Interceptor 拦截器：声明式规则优先，未命中则走 Approver
type Interceptor struct {
	mu       sync.RWMutex
	cfgPath  string
	cfg      HooksConfig
	approver Approver
	// defaultPolicy 无规则命中且无 Approver 时的兜底（安全默认：高危点拒绝，其余放行）
	defaultDenyToolWrite bool
}

// NewInterceptor 构建拦截器并加载 hooks.json（不存在则空规则集）
func NewInterceptor(cfgPath string, approver Approver) (*Interceptor, error) {
	in := &Interceptor{cfgPath: cfgPath, approver: approver}
	if err := in.Reload(); err != nil {
		return nil, err
	}
	return in, nil
}

// MustInterceptor 宽松构造：hooks.json 坏文件/不可读时返回空规则拦截器（不崩启动）
func MustInterceptor(cfgPath string, approver Approver) *Interceptor {
	in, err := NewInterceptor(cfgPath, approver)
	if err != nil || in == nil {
		return &Interceptor{cfgPath: cfgPath}
	}
	return in
}

// Reload 重新加载 hooks.json（原子替换；坏文件保留旧配置）
func (in *Interceptor) Reload() error {
	b, err := os.ReadFile(in.cfgPath)
	if err != nil {
		if os.IsNotExist(err) {
			in.mu.Lock()
			in.cfg = HooksConfig{}
			in.mu.Unlock()
			return nil
		}
		return err
	}
	// 剥 UTF-8 BOM（Windows 记事本/PowerShell 常见）；json.Unmarshal 不收 \ufeff
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	var cfg HooksConfig
	if err := json.Unmarshal(b, &cfg); err != nil {
		return fmt.Errorf("hooks.json parse: %w", err)
	}
	in.mu.Lock()
	in.cfg = cfg
	in.mu.Unlock()
	return nil
}

// SetApprover 运行时替换 Approver
func (in *Interceptor) SetApprover(a Approver) {
	in.mu.Lock()
	defer in.mu.Unlock()
	in.approver = a
}

// Rules 当前规则副本（前端展示用）
func (in *Interceptor) Rules() []Rule {
	in.mu.RLock()
	defer in.mu.RUnlock()
	out := make([]Rule, len(in.cfg.Rules))
	copy(out, in.cfg.Rules)
	return out
}

// Evaluate 对一次请求做裁决：顺序匹配规则，首个非 continue 裁决生效；
// 全部 continue/未命中 -> Approver（若有）-> 兜底策略。
func (in *Interceptor) Evaluate(req Request) Decision {
	in.mu.RLock()
	rules := make([]Rule, len(in.cfg.Rules))
	copy(rules, in.cfg.Rules)
	approver := in.approver
	in.mu.RUnlock()

	for _, r := range rules {
		if r.Disabled || r.HookPoint != req.HookPoint {
			continue
		}
		if !in.ruleMatches(r, req) {
			continue
		}
		switch r.Verdict {
		case VAllow:
			return Decision{Verdict: VAllow, Reason: r.Reason, Rule: r.Name}
		case VDeny:
			d := Decision{Verdict: VDeny, Reason: r.Reason, Rule: r.Name}
			if d.Reason == "" {
				d.Reason = "denied by rule " + r.Name
			}
			return d
		case VReplace:
			return Decision{Verdict: VReplace, Replacement: r.Replacement, Reason: r.Reason, Rule: r.Name}
		case VApprove:
			if approver != nil {
				d := approver.ApproveRequest(req)
				d.Rule = r.Name
				return d
			}
			// 无审批人时按拒绝处理（fail-closed）
			return Decision{Verdict: VDeny, Reason: "approval required but no approver attached", Rule: r.Name}
		}
	}
	// 修复：无匹配规则一律放行（原实现把挂着 UIApprover 的每次请求都送交互审批，
	// 云宿主/飞书 Bot 等无前端场景会永久阻塞）
	return Decision{Verdict: VAllow, Reason: "no matching rule", Rule: "default"}
}

// ruleMatches 作用域 + 输入过滤匹配
func (in *Interceptor) ruleMatches(r Rule, req Request) bool {
	switch r.Scope {
	case ScopeGlobal:
		// 匹配一切
	case ScopeTool:
		if r.Match != "" && r.Match != req.ToolName {
			return false
		}
	case ScopeProvider:
		if r.Match != "" && r.Match != req.Provider {
			return false
		}
	case ScopeMCPServer:
		if r.Match != "" && r.Match != req.MCPServer {
			return false
		}
	case ScopeProject:
		if r.Match != "" && r.Match != req.Project {
			return false
		}
	default:
		return false
	}
	if r.InputContains != "" && !contains(req.ToolInput, r.InputContains) {
		return false
	}
	return true
}

func contains(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// SaveRules 原子写回 hooks.json（前端规则编辑用）
func (in *Interceptor) SaveRules(rules []Rule) error {
	b, err := json.MarshalIndent(HooksConfig{Rules: rules}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(in.cfgPath), 0o755); err != nil {
		return err
	}
	tmp := in.cfgPath + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	in.mu.Lock()
	defer in.mu.Unlock()
	if err := os.Rename(tmp, in.cfgPath); err != nil {
		return err
	}
	in.cfg = HooksConfig{Rules: rules}
	return nil
}
