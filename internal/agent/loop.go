package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/hj/nex-a-promax/internal/approval"
	"github.com/hj/nex-a-promax/internal/kb"
	"github.com/hj/nex-a-promax/internal/translate"
	"github.com/hj/nex-a-promax/internal/mcpclient"
	"github.com/hj/nex-a-promax/internal/memory"
	"github.com/hj/nex-a-promax/internal/skills"
	"github.com/hj/nex-a-promax/internal/provider"
)

// ToolExecutor 工具执行器接口（M0 内置 shell/fs/edit；M1 接审批拦截器）
type ToolExecutor interface {
	Definitions() []provider.ToolDef
	Execute(ctx context.Context, name, input string) (string, error)
}

// LoopEvents agent loop 对前端的回调（Wails EventsEmit 桥接）
type LoopEvents struct {
	// OnTextDelta 文本增量
	OnTextDelta func(tabID, text string)
	// OnToolCall 工具调用（start/end）
	OnToolCall  func(tabID string, call provider.WireToolCall, phase string)
	// OnToolResult 工具结果
	OnToolResult func(tabID, toolCallID, name, result string, err bool)
	// OnTurnDone 一轮结束（含用量）
	OnTurnDone  func(tabID string, usage provider.TokenUsage, err error)
}

// Loop agent loop：一个 Tab 一个循环实例
type Loop struct {
	mu        sync.Mutex
	registry  *provider.Registry
	keys      provider.KeyStore
	tools     ToolExecutor
	events    LoopEvents
	cancels   map[string]context.CancelFunc
	// M1: 审批拦截（可选；nil = 不拦截）
	Approval *approval.Interceptor
	// M3: PPT 输出目录（可选；空 = make_pptx 不可用）
	DeckOutDir string
	// Telemetry 本地用量计数（nil = 不统计）
	Telemetry interface{ Count(name, tabID string) error }
	// F3.1: 剪贴板图片输出目录（可选；空 = read_clipboard_image 不可用）
	ClipboardDir string
	// M1: 记忆召回（可选；nil = 不注入）
	Memory *memory.Store
	// M2: MCP 服务器管理（可选；nil = 无 MCP 工具）
	MCP *mcpclient.Manager
	// M2: 技能（可选；nil = 无技能）
	Skills *skills.Store
	// M3: 知识库（可选；nil = 无知识检索）
	KB *kb.Store
	// KB 嵌入器（可选；nil = HashEmbed 词面兜底；与入库侧必须同家族）
	KBEmbedder kb.Embedder
	// M3: 翻译器（可选；nil = 无翻译工具）
	TT *translate.Translator
	// F2.1: effort 五档（tabID -> minimal/low/medium/high/max；空 = 不发送）
	Efforts map[string]string
	// F2.1: planner 双模型（tabID -> providerID；空 = 无 planner）
	Planners map[string]string
	// F2.1: quality floor（tabID -> standard/delivery；空 = off）
	Floors map[string]string
	// F4.1: 知识引用溯源（tabID -> 编号N -> 命中）
	citations map[string]map[int]kb.Hit
}

func NewLoop(reg *provider.Registry, keys provider.KeyStore, tools ToolExecutor, ev LoopEvents) *Loop {
	efforts := map[string]string{}
	planners := map[string]string{}
	return &Loop{Efforts: efforts, Planners: planners, registry: reg, keys: keys, tools: tools, events: ev, cancels: map[string]context.CancelFunc{}}
}

// SetEffortForTab 设置会话推理力度（F2.1 五档；空串清除）
func (l *Loop) SetEffortForTab(tabID, effort string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.Efforts == nil {
		l.Efforts = map[string]string{}
	}
	l.Efforts[tabID] = effort
}

// EffortForTab 读取会话推理力度
func (l *Loop) EffortForTab(tabID string) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.Efforts[tabID]
}

// RunTurnForTab 跑一轮对话（含 0..N 次工具调用）。
// 语义对齐原版 StartTurnForTab：追加 user 消息 -> 循环 { stream assistant -> tool_use? -> tool_result }
func (l *Loop) RunTurnForTab(ctx context.Context, sess *Session, tabID, userText string) error {
	// 会话增长治理：超阈值时先压缩（摘要+保留尾部，备份原文件）
	if _, err := sess.MaybeCompact(); err != nil {
		return fmt.Errorf("session compact failed: %w", err)
	}
	// M2: session.append 与 provider.request 拦截点（先于一切；deny → 拒绝本轮）
	if l.Approval != nil {
		d := l.Approval.Evaluate(approval.Request{
			HookPoint: approval.HookSessionAppend,
			TabID:     tabID,
			ToolName:  "session.append",
			ToolInput: userText,
		})
		if d.Verdict == approval.VDeny {
			return fmt.Errorf("session append denied: %s", d.Reason)
		}
		pd := l.Approval.Evaluate(approval.Request{
			HookPoint: approval.HookProviderReq,
			TabID:     tabID,
			ToolName:  l.providerID(),
			ToolInput: l.providerModel(),
		})
		if pd.Verdict == approval.VDeny || pd.Verdict == approval.VApprove {
			return fmt.Errorf("provider request denied: %s", pd.Reason)
		}
	}

	// 取 provider 与 key
	if l.registry == nil {
		return fmt.Errorf("no provider registry configured")
	}
	pc, err := l.registry.Default()
	if err != nil {
		return err
	}
	apiKey, err := l.keys.Get(pc.ID)
	if err != nil {
		return fmt.Errorf("BYOK key missing for %s: %w", pc.ID, err)
	}

	// 记录用户消息
	if err := sess.Append(Message{Role: RoleUser, Content: userText}); err != nil {
		return err
	}

	ctx, cancel := context.WithCancel(ctx)
	l.mu.Lock()
	l.cancels[tabID] = cancel
	l.mu.Unlock()
	defer func() {
		cancel()
		l.mu.Lock()
		delete(l.cancels, tabID)
		l.mu.Unlock()
	}()

	client := provider.NewOpenAICompatClient(pc.BaseURL, apiKey)
	for round := 0; round < 16; round++ { // 工具调用轮次上限（防失控）
		// 组装消息历史（wire 格式）+ 记忆召回注入 + planner 计划注入（不落历史）
		wireMsgs := l.toWire(sess)
		sysPrefix := []provider.ChatMessage{}
		if plan := l.planWithPlanner(ctx, tabID, userText); plan != "" {
			sysPrefix = append(sysPrefix, provider.ChatMessage{Role: "system", Content: plan})
		}
		if fp := l.qualityFloorPrefix(tabID); fp != "" {
			sysPrefix = append(sysPrefix, provider.ChatMessage{Role: "system", Content: fp})
		}
		if memCtx := l.memoryContext(userText); memCtx != "" {
			sysPrefix = append(sysPrefix, provider.ChatMessage{Role: "system", Content: memCtx})
		}
		if skCtx := l.skillsContext(); skCtx != "" {
			sysPrefix = append(sysPrefix, provider.ChatMessage{Role: "system", Content: skCtx})
		}
		if len(sysPrefix) > 0 {
			wireMsgs = append(sysPrefix, wireMsgs...)
		}
		var asstBuf strings.Builder
		var toolCalls []provider.WireToolCall
		var usage *provider.TokenUsage

		_, err = client.StreamChat(ctx, provider.ChatRequest{
			Model:    pc.Model,
			Messages: wireMsgs,
			Tools:    l.mergedToolDefs(),
			ReasoningEffort: l.EffortForTab(tabID),
		}, func(ev provider.StreamEvent) error {
			switch ev.Type {
			case "text_delta":
				asstBuf.WriteString(ev.TextDelta)
				if l.events.OnTextDelta != nil {
					l.events.OnTextDelta(tabID, ev.TextDelta)
				}
			case "tool_call_end":
				if ev.ToolCall != nil {
					toolCalls = append(toolCalls, *ev.ToolCall)
				}
			case "usage":
				usage = ev.Usage
			}
			return nil
		})
		if err != nil {
			if l.events.OnTurnDone != nil {
				l.events.OnTurnDone(tabID, provider.TokenUsage{}, err)
			}
			if l.Telemetry != nil {
				_ = l.Telemetry.Count("error", tabID)
			}
			return err
		}

		// assistant 消息落会话
		u := provider.TokenUsage{}
		if usage != nil {
			u = *usage
		}
		asstMsg := Message{
			Role: RoleAssistant,
			Content: asstBuf.String(),
			Model: pc.Model,
			Tokens: TokenUsage(u),
		}
		if len(toolCalls) > 0 {
			for _, tc := range toolCalls {
				asstMsg.ToolCalls = append(asstMsg.ToolCalls, ToolCall{ID: tc.ID, Name: tc.Function.Name, Input: tc.Function.Arguments})
			}
		}
		if err := sess.Append(asstMsg); err != nil {
			return err
		}

		// 无工具调用 -> 会话轮结束
		if len(toolCalls) == 0 {
			if l.events.OnTurnDone != nil {
				l.events.OnTurnDone(tabID, u, nil)
			}
			if l.Telemetry != nil {
				_ = l.Telemetry.Count("turn", tabID)
			}
			return nil
		}

		// 执行全部工具调用并落 tool 结果（M1: 经审批拦截器）
		for _, tc := range toolCalls {
			if l.events.OnToolCall != nil {
				l.events.OnToolCall(tabID, tc, "start")
			}
			result, execErr := l.executeWithApproval(ctx, tabID, tc)
			resultText := result
			isErr := false
			if execErr != nil {
				resultText = "ERROR: " + execErr.Error()
				isErr = true
			}
			if l.events.OnToolCall != nil {
				l.events.OnToolCall(tabID, tc, "end")
			}
			if l.events.OnToolResult != nil {
				l.events.OnToolResult(tabID, tc.ID, tc.Function.Name, resultText, isErr)
			}
			// tool 消息（openai wire: role=tool + tool_call_id）
			if err := sess.Append(Message{
				Role: RoleTool,
				Content: resultText,
				ToolCallID: tc.ID,
			}); err != nil {
				return err
			}
		}
		// 继续下一轮（模型消化工具结果）
	}
	err = fmt.Errorf("tool call rounds exceeded 16")
	if l.events.OnTurnDone != nil {
		l.events.OnTurnDone(tabID, provider.TokenUsage{}, err)
	}
	if l.Telemetry != nil {
		_ = l.Telemetry.Count("error", tabID)
	}
	return err
}

// toWire 把内部会话翻译成 openai wire 消息
func (l *Loop) toWire(sess *Session) []provider.ChatMessage {
	msgs := sess.Messages()
	out := make([]provider.ChatMessage, 0, len(msgs))
	for _, m := range msgs {
		switch m.Role {
		case RoleUser:
			out = append(out, provider.ChatMessage{Role: "user", Content: m.Content})
		case RoleAssistant:
			cm := provider.ChatMessage{Role: "assistant", Content: m.Content}
			for _, tc := range m.ToolCalls {
				var wtc provider.WireToolCall
				wtc.ID = tc.ID
				wtc.Type = "function"
				wtc.Function.Name = tc.Name
				wtc.Function.Arguments = tc.Input
				cm.ToolCalls = append(cm.ToolCalls, wtc)
			}
			out = append(out, cm)
		case RoleTool:
			out = append(out, provider.ChatMessage{Role: "tool", Content: m.Content, ToolCallID: m.ToolCallID})
		}
	}
	return out
}

// CancelJobForTab 取消当前轮（原版 CancelJobForTab 语义）
func (l *Loop) CancelJobForTab(tabID string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if c, ok := l.cancels[tabID]; ok {
		c()
	}
}


// providerID 当前默认 provider id（安全：registry 缺失返回空）
func (l *Loop) providerID() string {
	if l.registry == nil {
		return ""
	}
	if pc, err := l.registry.Default(); err == nil {
		return pc.ID
	}
	return ""
}

// providerModel 当前默认 provider 模型名
func (l *Loop) providerModel() string {
	if l.registry == nil {
		return ""
	}
	if pc, err := l.registry.Default(); err == nil {
		return pc.Model
	}
	return ""
}

// routeExecute 工具执行统一入口：mcp_ 前缀路由 MCP 服务器，其余走内置
func (l *Loop) routeExecute(ctx context.Context, tabID, name, input string) (string, error) {
	if name == "load_skill" {
		return l.loadSkill(input)
	}
	if name == "knowledge_search" {
		return l.knowledgeSearchCited(tabID, input)
	}
	if name == "translate_text" {
		return l.translateText(input)
	}
	if name == "translate_parallel" {
		return l.translateParallel(input)
	}
	if name == "make_pptx" {
		return l.makeDeck(ctx, input)
	}
	if name == "read_clipboard_image" {
		return l.grabClipboard()
	}
	if name == "propose_memory" {
		return l.proposeMemory(input)
	}
	if srvName, toolName, ok := splitMCPName(name); ok && l.MCP != nil {
		var args map[string]any
		_ = json.Unmarshal([]byte(input), &args)
		if srv, found := l.MCP.GetServer(srvName); found {
			return srv.CallTool(ctx, toolName, args)
		}
		return "", fmt.Errorf("mcp server %s not connected", srvName)
	}
	return l.tools.Execute(ctx, name, input)
}

// executeWithApproval M1 审批路径：拦截器在位则走 tool.before/after，否则直执行
func (l *Loop) executeWithApproval(ctx context.Context, tabID string, tc provider.WireToolCall) (string, error) {
	name := tc.Function.Name
	input := tc.Function.Arguments
	if l.Approval == nil {
		return l.routeExecute(ctx, tabID, name, input)
	}
	d := l.Approval.Evaluate(approval.Request{
		HookPoint: approval.HookToolBefore,
		TabID:     tabID,
		ToolName:  name,
		ToolInput: input,
	})
	switch d.Verdict {
	case approval.VDeny:
		return "[approval denied] tool=" + name + " reason=" + d.Reason, nil
	case approval.VReplace:
		input = d.Replacement
	}
	if l.Telemetry != nil {
		_ = l.Telemetry.Count("tool."+name, tabID)
	}
	result, execErr := l.routeExecute(ctx, tabID, name, input)
	if execErr != nil {
		return result, execErr
	}
	ad := l.Approval.Evaluate(approval.Request{
		HookPoint: approval.HookToolAfter,
		TabID:     tabID,
		ToolName:  name,
		ToolInput: result,
	})
	switch ad.Verdict {
	case approval.VDeny:
		return "[approval denied after execution] tool=" + name + " reason=" + ad.Reason, nil
	case approval.VReplace:
		return ad.Replacement, nil
	}
	return result, nil
}

// mergedToolDefs 内置工具 + 各 MCP 服务器工具合并
func (l *Loop) mergedToolDefs() []provider.ToolDef {
	var defs []provider.ToolDef
	if l.tools != nil {
		defs = l.tools.Definitions()
	}
	if l.ClipboardDir != "" {
		defs = append(defs, provider.ToolDef{
			Name:        "read_clipboard_image",
			Description: "Grab the current clipboard image (screenshot copy) and save it as PNG. Returns the file path for reference in later turns.",
			Parameters: map[string]interface{}{
				"type":                 "object",
				"properties":           map[string]interface{}{},
				"required":             []string{},
			},
		})
	}
	if l.TT != nil {
		defs = append(defs, provider.ToolDef{
			Name:        "translate_text",
			Description: "Translate text into a target language using the configured BYOK model.",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"text":        map[string]interface{}{"type": "string", "description": "Text to translate"},
					"target_lang": map[string]interface{}{"type": "string", "description": "Target language, e.g. English / 中文"},
				},
				"required": []string{"text"},
			},
		})
	if l.TT != nil {
		defs = append(defs, provider.ToolDef{
			Name:        "translate_parallel",
			Description: "Translate text with MULTIPLE BYOK providers in parallel; returns per-provider results and a recommended translation. Optional glossary enforces terminology.",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"text":        map[string]interface{}{"type": "string", "description": "Text to translate"},
					"target_lang": map[string]interface{}{"type": "string", "description": "Target language, e.g. Chinese"},
					"providers":   map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}, "description": "Optional provider IDs; empty = all configured"},
					"glossary":    map[string]interface{}{"type": "object", "description": "Optional term map source->translation"},
				},
				"required": []interface{}{"text", "target_lang"},
			},
		})
	}
	}
	if l.Memory != nil {
		defs = append(defs, provider.ToolDef{
			Name:        "propose_memory",
			Description: "Propose a memory revision (add or delete an entry in MEMORY.md). Takes effect only after the user approves it.",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"op":      map[string]interface{}{"type": "string", "enum": []string{"add", "del"}, "description": "add or delete"},
					"layer":   map[string]interface{}{"type": "string", "enum": []string{"global", "project"}, "description": "memory layer"},
					"section": map[string]interface{}{"type": "string", "description": "Section title (add only, e.g. prefs)"},
					"text":    map[string]interface{}{"type": "string", "description": "Entry text (delete matches by text)"},
				},
				"required": []string{"op", "layer", "text"},
			},
		})
	}
	if l.KB != nil {
		defs = append(defs, provider.ToolDef{
			Name:        "knowledge_search",
			Description: "Search the local knowledge base (RAG). Returns the most relevant chunks with document name and similarity score.",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"query": map[string]interface{}{"type": "string", "description": "Search query text"},
					"top_k": map[string]interface{}{"type": "integer", "description": "Max results (default 5)"},
				},
				"required": []string{"query"},
			},
		})
	}
	if l.Skills != nil {
		defs = append(defs, provider.ToolDef{
			Name:        "load_skill",
			Description: "Load an enabled skill by name and return its full content. Skills list is provided in system context.",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"name": map[string]interface{}{"type": "string", "description": "Skill name from the available skills list"},
				},
				"required": []string{"name"},
			},
		})
	}
	if l.DeckOutDir != "" {
		defs = append(defs, provider.ToolDef{
			Name:        "make_pptx",
			Description: "Generate a PowerPoint (.pptx) file with one title slide and bullet points. Returns the output file name.",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"title":    map[string]interface{}{"type": "string", "description": "Slide title"},
					"bullets":  map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}, "description": "Bullet points"},
					"filename": map[string]interface{}{"type": "string", "description": "Output file name without extension (default: deck)"},
				},
				"required": []string{"title", "bullets"},
			},
		})
	}
	if l.MCP == nil {
		return defs
	}
	for _, srvName := range l.MCP.ListServers() {
		if srv, ok := l.MCP.GetServer(srvName); ok {
			defs = append(defs, srv.Tools()...)
		}
	}
	return defs
}

// splitMCPName 拆 "mcp_<server>_<tool>"（server 名取首段，tool 名可含下划线）
func splitMCPName(name string) (server, tool string, ok bool) {
	if !strings.HasPrefix(name, "mcp_") {
		return "", "", false
	}
	rest := strings.TrimPrefix(name, "mcp_")
	i := strings.Index(rest, "_")
	if i <= 0 {
		return "", "", false
	}
	return rest[:i], rest[i+1:], true
}
