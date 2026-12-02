package agent

import (
	"context"
	"strings"
	"time"

	"github.com/hj/nex-a-promax/internal/provider"
)

// planner.go — F2.1 planner/default 双模型分工（复刻 SetPlannerModel 语义）
// planner 模型在每轮开始时先跑一次短请求生成计划摘要，注入 system 前缀；
// 计划不落 canonical 会话历史（plannerDisplaySuppressesCanonical 语义）。

// SetPlannerForTab 设置某 Tab 的 planner provider（providerID 空 = 关闭 planner）
func (l *Loop) SetPlannerForTab(tabID, providerID string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.Planners == nil {
		l.Planners = map[string]string{}
	}
	if providerID == "" {
		delete(l.Planners, tabID)
	} else {
		l.Planners[tabID] = providerID
	}
}

// PlannerForTab 返回 planner providerID（未设置返回 ""）
func (l *Loop) PlannerForTab(tabID string) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.Planners[tabID]
}

// planWithPlanner 用 planner provider 生成计划摘要（失败静默返回空——planner 是增强不是依赖）
func (l *Loop) planWithPlanner(ctx context.Context, tabID, userText string) string {
	pid := l.PlannerForTab(tabID)
	if pid == "" || l.registry == nil {
		return ""
	}
	pc, err := l.registry.Get(pid)
	if err != nil {
		return ""
	}
	key, err := l.keys.Get(pid)
	if err != nil {
		return ""
	}
	client := provider.NewOpenAICompatClient(pc.BaseURL, key)
	pctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	var sb strings.Builder
	_, err = client.StreamChat(pctx, provider.ChatRequest{
		Model: pc.Model,
		Messages: []provider.ChatMessage{
			{Role: "system", Content: "You are a planning assistant. Given the user task, output ONE short sentence (max 40 words) describing the execution plan. No preamble."},
			{Role: "user", Content: userText},
		},
	}, func(ev provider.StreamEvent) error {
		if ev.Type == "text_delta" {
			sb.WriteString(ev.TextDelta)
		}
		return nil
	})
	if err != nil {
		return ""
	}
	plan := strings.TrimSpace(sb.String())
	if plan == "" {
		return ""
	}
	return "[plan] " + plan
}