package agent

import (
	"context"
	"fmt"
	"time"
)

// SubagentDef 子智能体定义（PRD P0：可从 skills 或 API 注入）
type SubagentDef struct {
	Name     string // 标识（会话 tab 前缀 sub-<Name>）
	Prompt   string // 注入的指令前缀
	MaxTurns int    // 0 = 默认（预留）
}

// SubagentResult 一次子智能体运行结果
type SubagentResult struct {
	TabID   string   // 独立会话 ID（可 rewind/查看）
	Replies []string // 每轮 assistant 输出
}

// RunSubagent 在独立会话里跑子智能体：prompt 前缀 + 任务文本，跑 1 轮（tool-use 循环内含）。
// 结果消息留在子会话，最后 assistant 文本返回给调用方。
func (l *Loop) RunSubagent(ctx context.Context, dataDir, parentTabID string, def SubagentDef, task string) (*SubagentResult, error) {
	if def.Name == "" {
		return nil, fmt.Errorf("subagent name required")
	}
	if task == "" {
		return nil, fmt.Errorf("subagent task required")
	}
	tabID := fmt.Sprintf("sub-%s-%d", def.Name, time.Now().UnixNano()) // 每次运行独立会话，防同名历史污染/并发写冲突
	sess, err := OpenSession(dataDir, tabID)
	if err != nil {
		return nil, err
	}
	// 复用主 loop（同一 provider/工具/审批），prompt 前缀注入本轮 user 文本
	userText := task
	if def.Prompt != "" {
		userText = def.Prompt + "\n\nTask: " + task
	}
	if err := l.RunTurnForTab(ctx, sess, tabID, userText); err != nil {
		return nil, err
	}
	res := &SubagentResult{TabID: tabID}
	for _, m := range sess.Messages() {
		if m.Role == RoleAssistant && m.Content != "" {
			res.Replies = append(res.Replies, m.Content)
		}
	}
	return res, nil
}
