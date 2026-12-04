package main

import (
	"os/exec"
	"net/http"
	"context"
	"sync"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/hj/nex-a-promax/internal/agui"
	"github.com/hj/nex-a-promax/internal/agent"
	"github.com/hj/nex-a-promax/internal/export"
	"github.com/hj/nex-a-promax/internal/search"
	"github.com/hj/nex-a-promax/internal/daily"
	"github.com/hj/nex-a-promax/internal/feishubot"
	"github.com/hj/nex-a-promax/internal/heartbeat"
	"strings"

	"github.com/hj/nex-a-promax/internal/kb"
	"github.com/hj/nex-a-promax/internal/ota"
	"github.com/hj/nex-a-promax/internal/spread"
	"github.com/hj/nex-a-promax/internal/telemetry"
	"github.com/hj/nex-a-promax/internal/translate"
	"github.com/hj/nex-a-promax/internal/account"
	"github.com/hj/nex-a-promax/internal/approval"
	"github.com/hj/nex-a-promax/internal/mcpclient"
	"github.com/hj/nex-a-promax/internal/memory"
	"github.com/hj/nex-a-promax/internal/provider"
	"github.com/hj/nex-a-promax/internal/skills"
	"github.com/hj/nex-a-promax/internal/store"
	"github.com/hj/nex-a-promax/internal/tray"
	"github.com/hj/nex-a-promax/internal/tool"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"errors"
)

// App 是 Wails 绑定的应用层：ForTab API 族从这里暴露给前端。
type App struct {
	ctx         context.Context
	dataDir     string
	man         *agent.Manager
	loop        *agent.Loop
	reg         *provider.Registry
	keys        provider.KeyStore
	workDir     string
	wsList      []string // F1.5 最近工作区（持久化 workspaces.json）
	approval    *approval.Interceptor
	uiApprover  *approval.UIApprover
	mem         *memory.Store
	mcp         *mcpclient.Manager
	mcpCfg      *mcpclient.ConfigFile
	store       *store.Store
	skills      *skills.Store
	kb          *kb.Store
	tele        *telemetry.Counter
	aguiReg     *agui.Registry
	cloudSrv    *http.Server
	feishuSrv   *http.Server
	accounts    *account.Store
	acctUser    string // 当前登录用户名（空=未登录/未启用）
	daily       *daily.ReportStore
	dailySrc    *daily.SourceFile
	dailyEng    *daily.Engine
	heartbeat   *heartbeat.Scheduler
	aguiBridge  *agent.AGUIBridge
	aguiBridges map[string]*agent.AGUIBridge
	aguiMu      sync.Mutex
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	// 数据目录：~/AppData/Roaming 或 $HOME/.nex-a-promax
	home, _ := os.UserHomeDir()
	a.dataDir = filepath.Join(home, ".nex-a-promax")
	_ = os.MkdirAll(a.dataDir, 0o755)
	a.workDir = home
	// F1.5: 恢复最近工作区列表
	if b, err := os.ReadFile(filepath.Join(a.dataDir, "workspaces.json")); err == nil {
		_ = json.Unmarshal(b, &a.wsList)
	}

	// provider registry + keyring
	a.reg = provider.NewRegistry()
	for _, p := range provider.BuiltinPresets {
		a.reg.Register(p)
	}
	_ = a.reg.LoadFrom(a.providersPath())
	// E2E 后门：NEXA_E2E_BASEURL 指向 mock openai-compat 服务器时注册 e2e provider 并设默认（联调用）
	if v := os.Getenv("NEXA_E2E_BASEURL"); v != "" {
		_ = a.reg.Upsert(provider.ProviderConfig{ID: "e2e", Name: "E2E Mock", Wire: provider.WireOpenAICompat, BaseURL: v, Model: "e2e-mock"})
		_ = a.reg.SetDefaultForTab("e2e")
	}
	a.keys = provider.NewFileKeyStore(a.dataDir)

	// Tab 管理器（布局恢复）
	man, err := agent.NewManager(a.dataDir)
	if err != nil {
		runtime.LogErrorf(ctx, "tab manager: %v", err)
	}
	a.man = man

	// M1: 审批拦截器 + UI Approver
	// 坏 hooks.json 不该崩整个应用：MustInterceptor 空规则兜底
	a.approval = approval.MustInterceptor(filepath.Join(a.dataDir, "hooks.json"), nil)
	a.uiApprover = approval.NewUIApprover(func(event string, data ...interface{}) {
		runtime.EventsEmit(ctx, event, data...)
	})
	a.approval.SetApprover(a.uiApprover)

	// agent loop + 工具
	btools := tool.NewBuiltin(a.workDir)
	a.loop = agent.NewLoop(a.reg, a.keys, btools, agent.LoopEvents{
		OnTextDelta: func(tabID, text string) {
			a.bridgeFor(tabID).TextDelta(text)
			runtime.EventsEmit(ctx, "agent:text_delta", map[string]string{"tabId": tabID, "text": text})
		},
		OnToolCall: func(tabID string, call provider.WireToolCall, phase string) {
			runtime.EventsEmit(ctx, "agent:tool_call", map[string]interface{}{
				"tabId": tabID, "id": call.ID, "name": call.Function.Name,
				"arguments": call.Function.Arguments, "phase": phase})
		},
		OnToolResult: func(tabID, callID, name, result string, isErr bool) {
			a.bridgeFor(tabID).ToolCall(callID, name, "", result, isErr)
			runtime.EventsEmit(ctx, "agent:tool_result", map[string]interface{}{
				"tabId": tabID, "callId": callID, "name": name, "result": result, "error": isErr})
		},
		OnTurnDone: func(tabID string, usage provider.TokenUsage, err error) {
			evt := map[string]interface{}{"tabId": tabID, "usage": usage}
			if err != nil {
				evt["error"] = err.Error()
				a.bridgeFor(tabID).RunError("TURN_ERROR", err.Error())
			}
			runtime.EventsEmit(ctx, "agent:turn_done", evt)
			// M2: 用量先落本地（断网可用）
			if err == nil && a.store != nil {
				mdl := ""
				if pc, perr := a.reg.Default(); perr == nil {
					mdl = pc.Model
				}
				_ = a.store.RecordUsage(tabID, mdl, int64(usage.Input), int64(usage.Output), int64(usage.Reasoning), int64(usage.Cached), time.Now())
			}
		},
	})
	a.aguiReg = agui.NewRegistry()
	a.aguiBridges = map[string]*agent.AGUIBridge{}
	a.aguiBridge = agent.NewAGUIBridge("tab", "run", func(frame string) {
		runtime.EventsEmit(ctx, "agui:frame", frame)
		// 云宿主同源广播（SSE 订阅者）
		if a.aguiReg != nil {
			a.aguiReg.HubFor("tab").Publish(frame)
		}
	})
	// M4: 云宿主 SSE 端点（可选；NEXA_CLOUD_ADDR=:8090 启用）
	if addr := os.Getenv("NEXA_CLOUD_ADDR"); addr != "" {
		mux := http.NewServeMux()
		aguiSrv := &agui.Server{
			Reg: a.aguiReg,
			Runner: func(tabID, text string) error {
				sess, err := agent.OpenSession(a.dataDir, tabID)
				if err != nil {
					return err
				}
				return a.loop.RunTurnForTab(context.Background(), sess, tabID, text)
			},
		}
		mux.Handle("/api/", aguiSrv)
		a.cloudSrv = &http.Server{Addr: addr, Handler: mux}
		go func() {
			_ = a.cloudSrv.ListenAndServe()
		}()
		runtime.LogInfof(ctx, "cloud host listening on %s", addr)
	}
	// M4: 系统托盘
	tray.Start(tray.Actions{
		Show: func() {
			runtime.WindowUnminimise(ctx)
			runtime.WindowShow(ctx)
		},
		CheckUpd: func() {
			if oc, err := a.otaClient(); err == nil && oc != nil {
				if m, cerr := oc.Check(context.Background()); cerr == nil && m != nil {
					runtime.EventsEmit(ctx, "ota:available", m)
				}
			}
		},
		Quit: func() {
			runtime.Quit(ctx)
		},
	})

	// M4: 飞书 Bot（可选；NEXA_FEISHU_APP_ID/SECRET + NEXA_FEISHU_ADDR=:8091 启用）
	if appID := os.Getenv("NEXA_FEISHU_APP_ID"); appID != "" && os.Getenv("NEXA_FEISHU_SECRET") != "" && os.Getenv("NEXA_FEISHU_ADDR") != "" {
		runner := func(rctx context.Context, chatID, text string) (string, error) {
			sess, err := agent.OpenSession(a.dataDir, "feishu-"+chatID)
			if err != nil {
				return "", err
			}
			if err := a.loop.RunTurnForTab(rctx, sess, "feishu-"+chatID, text); err != nil {
				return "", err
			}
			// 取最后一条 assistant 消息作回复
			msgs := sess.Messages()
			for i := len(msgs) - 1; i >= 0; i-- {
				if msgs[i].Role == "assistant" {
					return msgs[i].Content, nil
				}
			}
			return "", fmt.Errorf("no assistant reply")
		}
		bot := feishubot.NewBot(feishubot.Config{
			AppID:      appID,
			AppSecret:  os.Getenv("NEXA_FEISHU_SECRET"),
			AllowChats: allowChats(),
		}, runner)
		mux := http.NewServeMux()
		mux.Handle("/callback", bot)
		a.feishuSrv = &http.Server{Addr: os.Getenv("NEXA_FEISHU_ADDR"), Handler: mux}
		go func() {
			_ = a.feishuSrv.ListenAndServe()
		}()
		runtime.LogInfof(ctx, "feishu bot listening on %s", os.Getenv("NEXA_FEISHU_ADDR"))
	}
	a.mem = memory.NewStore(a.dataDir, a.workDir)
	a.mcp = mcpclient.NewManager()
	a.mcpCfg = mcpclient.NewConfigFile(a.dataDir)
	for _, cfg := range a.mcpCfg.Load() {
		if _, err := a.mcp.Start(context.Background(), cfg); err != nil {
			runtime.LogWarningf(ctx, "mcp %s autostart failed: %v", cfg.Name, err)
		}
	}
	st, serr := store.Open(a.dataDir)
	if serr == nil {
		a.store = st
		if a.man != nil {
			a.man.Catalog = st // F1.1: 关闭 Tab 归档到 catalog
		}
		a.kb = kb.NewStore(st.Catalog)
		a.accounts = account.NewStore(a.dataDir)
		a.tele = telemetry.NewCounter(filepath.Join(a.dataDir, "telemetry.json"))
		a.loop.Telemetry = a.tele
		if os.Getenv("NEXA_TELEMETRY") == "1" {
			_ = a.tele.SetEnabled(true)
		}
		a.loop.KB = a.kb
		a.loop.KBEmbedder = kb.NewWordEmbedder()
		a.loop.TT = translate.NewTranslator(a.reg, a.keys)
		a.loop.DeckOutDir = filepath.Join(a.dataDir, "decks")
		_ = os.MkdirAll(a.loop.DeckOutDir, 0o755)
		a.loop.ClipboardDir = filepath.Join(a.dataDir, "clipboard")
	}
	a.skills = skills.NewStore(a.workDir)
	a.loop.Skills = a.skills
	a.loop.Approval = a.approval
	a.loop.Memory = a.mem
	a.loop.MCP = a.mcp

	// M3: 日报跑批（心跳调度）
	a.daily = daily.NewReportStore(st.Task)
	engine := daily.NewEngine(daily.BuiltinDefaults()...)
	a.dailySrc = daily.NewSourceFile(a.dataDir)
	for _, cs := range a.dailySrc.Load() {
		if cs.Disabled {
			continue
		}
		engine.AddSource(&daily.RSSSource{SrcName: cs.Name, URL: cs.URL})
	}
	a.dailyEng = engine
	job := &daily.DailyJob{Engine: engine, Store: a.daily}
	if tpl, terr := daily.LoadTemplate(a.dataDir); terr == nil && tpl != nil {
		job.Template = tpl
	} else if terr != nil {
		fmt.Println("daily template load:", terr)
	}
	a.heartbeat = heartbeat.NewScheduler()
	a.heartbeat.Register(job)
	hbCtx, hbCancel := context.WithCancel(ctx)
	_ = hbCancel // 随 app 生命周期；shutdown 时随进程退出
	a.heartbeat.Start(hbCtx)
}

// ===== M1 审批 API（ForTab 族）=====

// SetApprovalDecisionForTab 前端审批回执
func (a *App) SetApprovalDecisionForTab(requestID string, allow bool, reason string) bool {
	if a.uiApprover == nil {
		return false
	}
	return a.uiApprover.Resolve(requestID, allow, reason)
}

// ListApprovalRulesForTab 列出规则
func (a *App) ListApprovalRulesForTab() []approval.Rule {
	return a.approval.Rules()
}

// SaveApprovalRulesForTab 保存规则（前端规则编辑器）
func (a *App) SaveApprovalRulesForTab(rules []approval.Rule) error {
	return a.approval.SaveRules(rules)
}

// ReloadApprovalRulesForTab 重载 hooks.json
func (a *App) ReloadApprovalRulesForTab() error {
	return a.approval.Reload()
}

// ===== M1 rewind API（ForTab 族）=====

// ListRewindPointsForTab 列出 Tab 的回退点
// F1.1: 折叠归档——列出已关闭（折叠）的会话
func (a *App) ListFoldedSessionsForTab() ([]store.CatalogSession, error) {
	if a.store == nil {
		return nil, fmt.Errorf("store not ready")
	}
	all, err := a.store.ListCatalogSessions()
	if err != nil {
		return nil, err
	}
	folded := []store.CatalogSession{}
	for _, s := range all {
		if s.Folded {
			folded = append(folded, s)
		}
	}
	return folded, nil
}

// F1.1: 恢复归档 Tab——重建 Tab 并回放历史会话
func (a *App) RestoreTabForTab(tabID, title string) (agent.Tab, error) {
	if a.man == nil {
		return agent.Tab{}, fmt.Errorf("tab manager not ready")
	}
	return a.man.RestoreArchivedTabForTab(tabID, title)
}

func (a *App) ListRewindPointsForTab(tabID string) ([]agent.RewindPoint, error) {
	sess, err := a.man.GetSessionForTab(tabID)
	if err != nil {
		return nil, err
	}
	return sess.ListRewindPointsForTab(), nil
}

// RewindTabForTab 回退到指定点
func (a *App) RewindTabForTab(tabID string, point agent.RewindPoint) error {
	sess, err := a.man.GetSessionForTab(tabID)
	if err != nil {
		return err
	}
	return sess.RewindForTab(point)
}

// RewindTabToPointForTab 按行号回退（前端友好封装：查 ListRewindPoints 匹配 LineIndex）
func (a *App) RewindTabToPointForTab(tabID string, lineIndex int) error {
	sess, err := a.man.GetSessionForTab(tabID)
	if err != nil {
		return err
	}
	points := sess.ListRewindPointsForTab()
	for _, p := range points {
		if p.LineIndex == lineIndex {
			return sess.RewindForTab(p)
		}
	}
	return fmt.Errorf("no rewind point at line %d", lineIndex)
}

// ===== M1 记忆 API（ForTab 族）=====

// AddMemoryForTab 写记忆
func (a *App) AddMemoryForTab(layer, section, text string) error {
	return a.mem.Add(memory.Layer(layer), section, text)
}

// ListMemoryForTab 列某层
func (a *App) ListMemoryForTab(layer string) ([]memory.Hit, error) {
	return a.mem.List(memory.Layer(layer))
}

// DeleteMemoryForTab 删某条
func (a *App) DeleteMemoryForTab(layer, text string) error {
	return a.mem.Delete(memory.Layer(layer), text)
}

// RecallMemoryForTab 关键词召回
func (a *App) RecallMemoryForTab(keywords []string, limit int) []memory.Hit {
	return a.mem.Recall(keywords, limit)
}

// MemoryExportResult 导出结果（Wails 多返回值只留最后一个非 error，改用结构体）
type MemoryExportResult struct {
	Count int    `json:"count"`
	Path  string `json:"path"`
}

// MemoryExportForTab 把两层记忆导出为 JSON bundle
func (a *App) MemoryExportForTab() (*MemoryExportResult, error) {
	path := filepath.Join(a.dataDir, "memory-bundle.json")
	n, err := a.mem.ExportAll(path)
	if err != nil {
		return nil, err
	}
	return &MemoryExportResult{Count: n, Path: path}, nil
}

// MemoryImportForTab 从 JSON bundle 合并导入记忆（merge=true 去重合并，false 替换）
func (a *App) MemoryImportForTab(path string, merge bool) (int, error) {
	return a.mem.ImportAll(path, merge)
}

// GlobalSearchForTab 跨会话全局搜索（每个 tab 最多 10 条命中，最多扫 50 个 tab）
func (a *App) GlobalSearchForTab(tabID string, query string) (*search.Result, error) {
	return search.Search(a.dataDir, query, 10, 50)
}
// ExportSessionForTab 把 tab 会话导出为 markdown（dataDir/exports/），返回绝对路径
func (a *App) ExportSessionForTab(tabID string) (string, error) {
	sess, err := agent.OpenSession(a.dataDir, tabID)
	if err != nil {
		return "", err
	}
	model := ""
	if pc, err := a.reg.Default(); err == nil {
		model = pc.Model
	}
	return export.Export(a.dataDir, tabID, sess.Messages(), model)
}
// ListKbCitationsForTab 当前 tab 的【知识N】引用映射
func (a *App) ListKbCitationsForTab(tabID string) map[int]kb.Hit {
	return a.loop.CitationsFor(tabID)
}

// ListMemoryRevisionsForTab 记忆修订清单（status: "" 全部 / pending / approved / rejected）
func (a *App) ListMemoryRevisionsForTab(status string) []memory.Revision {
	return a.mem.ListRevisions(status)
}

// ResolveMemoryRevisionForTab 审批记忆修订（approve→执行 add/del；false→拒绝）
func (a *App) ResolveMemoryRevisionForTab(id string, approve bool) (memory.Revision, error) {
	return a.mem.Resolve(id, approve)
}

// ===== M2 MCP API（ForTab 族）=====

// StartMCPServerForTab 连接一个 MCP 服务器（stdio），完成握手与工具发现
func (a *App) StartMCPServerForTab(cfg mcpclient.Config) (string, error) {
	s, err := a.mcp.Start(context.Background(), cfg)
	if err != nil {
		return "", err
	}
	if a.mcpCfg != nil {
		_ = a.mcpCfg.Upsert(cfg)
	}
	return fmt.Sprintf("connected %s: %d tools", s.Name, len(s.Tools())), nil
}

// StopMCPServerForTab 断开
func (a *App) StopMCPServerForTab(name string) error {
	s, ok := a.mcp.GetServer(name)
	if !ok {
		return fmt.Errorf("mcp server %s not connected", name)
	}
	err := s.Stop()
	_ = err
	return nil
}

// ListMCPConfigsForTab 持久化的服务器配置清单（mcp.json）
func (a *App) ListMCPConfigsForTab() []mcpclient.Config {
	if a.mcpCfg == nil {
		return []mcpclient.Config{}
	}
	return a.mcpCfg.Load()
}

// RemoveMCPServerForTab 断开并从 mcp.json 删除
func (a *App) RemoveMCPServerForTab(name string) error {
	if err := a.mcpCfg.Remove(name); err != nil {
		return err
	}
	if s, ok := a.mcp.GetServer(name); ok {
		_ = s.Stop()
	}
	return nil
}

// ===== M2 skills API（ForTab 族）=====

// ListSkillsForTab 扫描已挂载技能
func (a *App) ListSkillsForTab() []skills.Skill {
	out, err := a.skills.Scan()
	if err != nil {
		return []skills.Skill{}
	}
	return out
}

// SetSkillEnabledForTab 启用/停用（对齐原版 SetSkillEnabled）
func (a *App) SetSkillEnabledForTab(name string, enabled bool) error {
	return a.skills.SetEnabled(name, enabled)
}

// ===== M2 usage API（ForTab 族）=====

// UsageSummaryForTab 读按日按模型聚合（默认近 30 天）
func (a *App) UsageSummaryForTab(fromDay, toDay string) []store.UsageDay {
	if a.store == nil {
		return []store.UsageDay{}
	}
	out, err := a.store.UsageSummary(fromDay, toDay)
	if err != nil {
		return []store.UsageDay{}
	}
	return out
}

// ListMCPServersForTab 已连接服务器与其工具数
func (a *App) ListMCPServersForTab() []map[string]any {
	out := []map[string]any{}
	for _, name := range a.mcp.ListServers() {
		s, _ := a.mcp.GetServer(name)
		n := 0
		if s != nil {
			n = len(s.Tools())
		}
		out = append(out, map[string]any{"name": name, "tools": n})
	}
	return out
}

// OnBeforeClose 点 X 不退出，缩到托盘（托盘"退出"才真退）。
func (a *App) OnBeforeClose(ctx context.Context) bool {
	runtime.WindowHide(ctx)
	return true // true = 阻止默认关闭
}
func (a *App) shutdown(ctx context.Context) {
	if a.heartbeat != nil {
		a.heartbeat.Stop()
	}
	if a.cloudSrv != nil {
		_ = a.cloudSrv.Close()
	}
	if a.feishuSrv != nil {
		_ = a.feishuSrv.Close()
	}
	tray.Stop()
}

// ===== Tab API（ForTab 族）=====

// CreateTabForTab 新建 Tab
func (a *App) CreateTabForTab(title string) (agent.Tab, error) {
	return a.man.CreateTabForTab(title)
}

// ListTabsForTab 全部 Tab
func (a *App) ListTabsForTab() []agent.Tab {
	return a.man.ListTabsForTab()
}

// ActivateTabForTab 激活 Tab
func (a *App) ActivateTabForTab(tabID string) error {
	return a.man.ActivateTabForTab(tabID)
}

// RenameTabForTab 重命名 Tab
func (a *App) RenameTabForTab(tabID, title string) error {
	return a.man.RenameTabForTab(tabID, title)
}

// CloseTabWithPolicy 关闭 Tab
func (a *App) CloseTabWithPolicy(tabID string) error {
	return a.man.CloseTabWithPolicy(tabID)
}

// GetMessagesForTab 会话历史
func (a *App) GetMessagesForTab(tabID string) ([]agent.Message, error) {
	sess, err := a.man.GetSessionForTab(tabID)
	if err != nil {
		return nil, err
	}
	return sess.Messages(), nil
}

// SubmitRemoteTab 提交用户输入并跑一轮 agent loop（原版 SubmitRemoteTab 语义）
func (a *App) SubmitRemoteTab(tabID, text string) error {
	sess, err := a.man.GetSessionForTab(tabID)
	if err != nil {
		return err
	}
	go func() {
		if err := a.loop.RunTurnForTab(a.ctx, sess, tabID, text); err != nil {
			runtime.LogErrorf(a.ctx, "turn error: %v", err)
		}
	}()
	return nil
}

// CancelJobForTab 取消当前轮
func (a *App) CancelJobForTab(tabID string) {
	a.loop.CancelJobForTab(tabID)
}

// ===== Provider / BYOK API =====

// ListProviders 渠道清单（不含 key）
func (a *App) ListProviders() []provider.ProviderConfig {
	return a.reg.List()
}

// SetProviderKeyForTab 保存 BYOK key
func (a *App) SetProviderKeyForTab(providerID, apiKey string) error {
	return a.keys.Set(providerID, apiKey)
}

// HasProviderKeyForTab 是否已配置 key（不回传 key 本体）
func (a *App) HasProviderKeyForTab(providerID string) (bool, error) {
	_, err := a.keys.Get(providerID)
	if err == nil {
		return true, nil
	}
	return false, nil
}

// providersPath 自定义渠道持久化文件
func (a *App) providersPath() string {
	return filepath.Join(a.dataDir, "providers.json")
}

// UpsertProviderForTab 新增/更新自定义渠道（Go 侧强校验，不信任前端）
func (a *App) UpsertProviderForTab(c provider.ProviderConfig) error {
	if err := a.reg.Upsert(c); err != nil {
		return err
	}
	return a.reg.SaveTo(a.providersPath())
}

// DeleteProviderForTab 删除自定义渠道
func (a *App) DeleteProviderForTab(providerID string) error {
	if err := a.reg.Delete(providerID); err != nil {
		return err
	}
	return a.reg.SaveTo(a.providersPath())
}

// SetDefaultProviderForTab 设置默认渠道
func (a *App) SetDefaultProviderForTab(providerID string) error {
	if err := a.reg.SetDefaultForTab(providerID); err != nil {
		return err
	}
	return a.reg.SaveTo(a.providersPath())
}

// SetEffortForTab 设置会话推理力度（F2.1 五档）
func (a *App) SetEffortForTab(tabID, effort string) error {
	switch effort {
	case "", "minimal", "low", "medium", "high", "max":
		a.loop.SetEffortForTab(tabID, effort)
		return nil
	}
	return fmt.Errorf("invalid effort: %s", effort)
}

// SetPlannerForTab 设置 planner 模型（Go 侧强校验 providerID 存在；"" = 关闭）
func (a *App) SetPlannerForTab(tabID, providerID string) error {
	if providerID != "" {
		if _, err := a.reg.Get(providerID); err != nil {
			return fmt.Errorf("unknown planner provider: %s", providerID)
		}
	}
	a.loop.SetPlannerForTab(tabID, providerID)
	return nil
}

// PlannerForTab 当前 planner provider（未设置返回 ""）
// ContextStatsForTab 当前会话上下文占用估算（字符数/近似 token/消息数/工具调用数）
func (a *App) ContextStatsForTab(tabID string) map[string]int {
	sess, err := a.man.GetSessionForTab(tabID)
	if err != nil || sess == nil {
		return map[string]int{"chars": 0, "approxTokens": 0, "messages": 0, "toolCalls": 0}
	}
	chars, toks, msgs, tcs := sess.ContextStats()
	return map[string]int{"chars": chars, "approxTokens": toks, "messages": msgs, "toolCalls": tcs}
}

// QualityFloorForTab 返回当前 tab 的质量底线（"" = off）
func (a *App) QualityFloorForTab(tabID string) string {
	return a.loop.QualityFloorForTab(tabID)
}

// SetQualityFloorForTab 设置质量底线（Go 侧枚举校验；"" = 关闭）
func (a *App) SetQualityFloorForTab(tabID, floor string) error {
	switch floor {
	case "", agent.QualityFloorStandard, agent.QualityFloorDelivery:
		a.loop.SetQualityFloorForTab(tabID, floor)
		return nil
	}
	return fmt.Errorf("invalid quality floor: %s", floor)
}

func (a *App) PlannerForTab(tabID string) string {
	return a.loop.PlannerForTab(tabID)
}

// DefaultProviderForTab 当前默认渠道
func (a *App) DefaultProviderForTab() (provider.ProviderConfig, error) {
	return a.reg.Default()
}

// SetWorkDirForTab 设置工作目录（工具执行根）并记录为最近工作区
func (a *App) SetWorkDirForTab(dir string) error {
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return fmt.Errorf("not a directory: %s", dir)
	}
	a.workDir = dir
	a.rememberWorkspace(dir)
	return nil
}

// GetWorkDirForTab 当前工作目录
func (a *App) GetWorkDirForTab() string {
	return a.workDir
}

// rememberWorkspace 记录最近工作区（去重、最多 8 个、持久化 workspaces.json）
func (a *App) rememberWorkspace(dir string) {
	out := []string{dir}
	for _, w := range a.wsList {
		if w != dir && len(out) < 8 {
			out = append(out, w)
		}
	}
	a.wsList = out
	b, _ := json.Marshal(out)
	_ = os.WriteFile(filepath.Join(a.dataDir, "workspaces.json"), b, 0o600)
}

// ListRecentWorkspacesForTab 最近工作区列表（F1.5）
func (a *App) ListRecentWorkspacesForTab() []string {
	return a.wsList
}

// ListWorkspaceDirsForTab 枚举某工作区下的子目录 + 顶层文件（项目树 v1）
func (a *App) ListWorkspaceDirsForTab(dir string) ([]string, error) {
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return nil, fmt.Errorf("not a directory: %s", dir)
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range ents {
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		if e.IsDir() {
			out = append(out, name+"/")
		} else {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out, nil
}
// KbAddDocForTab 添加/替换知识文档（分块+向量化入库）
func (a *App) KbAddDocForTab(name, text string) error {
	if a.kb == nil {
		return fmt.Errorf("knowledge base not ready")
	}
	// 本地语义嵌入（纯 Go，词序感知）；远程 /embeddings 通道后续按 provider 配置接入
	return a.kb.AddDoc(context.Background(), name, text, kb.NewWordEmbedder())
}

// KbListDocsForTab 文档列表
func (a *App) KbListDocsForTab() ([]kb.Doc, error) {
	if a.kb == nil {
		return nil, fmt.Errorf("knowledge base not ready")
	}
	return a.kb.ListDocs()
}

// KbRemoveDocForTab 删除文档
func (a *App) KbRemoveDocForTab(name string) error {
	if a.kb == nil {
		return fmt.Errorf("knowledge base not ready")
	}
	return a.kb.RemoveDoc(name)
}

// KbSearchForTab 直接检索（调试/面板预览）
func (a *App) KbSearchForTab(query string, topK int) ([]kb.Hit, error) {
	if a.kb == nil {
		return nil, fmt.Errorf("knowledge base not ready")
	}
	return a.kb.Search(kb.WordHashEmbed(query), topK)
}

// ===== M3 日报 API（ForTab 族）=====

// DailyReportsForTab 最近 N 天日报列表（预览）
func (a *App) DailyReportsForTab(limit int) ([]daily.Report, error) {
	if a.daily == nil {
		return nil, fmt.Errorf("daily store not ready")
	}
	return a.daily.ListReports(limit)
}

// DailyReportForTab 某日全文
func (a *App) DailyReportForTab(day string) (*daily.Report, error) {
	if a.daily == nil {
		return nil, fmt.Errorf("daily store not ready")
	}
	return a.daily.GetReport(day)
}

// DailyGenerateForTab 手动触发生成当日日报

// DailyTemplateGetForTab 读取日报模板（未配置返回 nil）
func (a *App) DailyTemplateGetForTab() (*daily.Template, error) {
	return daily.LoadTemplate(a.dataDir)
}

// DailyTemplateSaveForTab 保存日报模板（nil 字段回落默认）
func (a *App) DailyTemplateSaveForTab(t *daily.Template) error {
	if t == nil {
		return errors.New("template is required")
	}
	return daily.SaveTemplate(a.dataDir, t)
}

func (a *App) DailyGenerateForTab() error {
	if a.heartbeat == nil || a.daily == nil {
		return fmt.Errorf("daily not configured")
	}
	job := &daily.DailyJob{Engine: a.dailyEng, Store: a.daily}
	return job.Run(context.Background())
}

// ListDailySourcesForTab 自定义源清单
func (a *App) ListDailySourcesForTab() []daily.CustomSource {
	if a.dailySrc == nil {
		return []daily.CustomSource{}
	}
	return a.dailySrc.Load()
}

// AddDailySourceForTab 新增/更新自定义 RSS 源（立即挂进引擎，disabled 除外）
func (a *App) AddDailySourceForTab(name, u string) error {
	if a.dailySrc == nil {
		return fmt.Errorf("daily not configured")
	}
	if err := a.dailySrc.Add(name, u, false); err != nil {
		return err
	}
	if a.dailyEng != nil {
		a.dailyEng.AddSource(&daily.RSSSource{SrcName: name, URL: u})
	}
	return nil
}

// RemoveDailySourceForTab 删除自定义源（引擎侧下轮自然消失——Engine 无移除接口，重建引擎）
func (a *App) RemoveDailySourceForTab(name string) error {
	if a.dailySrc == nil {
		return fmt.Errorf("daily not configured")
	}
	if err := a.dailySrc.Remove(name); err != nil {
		return err
	}
	// 重建引擎（保留静态源 + 剩余自定义源）
	engine := daily.NewEngine(daily.BuiltinDefaults()...)
	for _, cs := range a.dailySrc.Load() {
		if cs.Disabled {
			continue
		}
		engine.AddSource(&daily.RSSSource{SrcName: cs.Name, URL: cs.URL})
	}
	a.dailyEng = engine
	return nil
}

// HeartbeatStatusForTab 调度状态
func (a *App) HeartbeatStatusForTab() []heartbeat.JobStatus {
	if a.heartbeat == nil {
		return nil
	}
	return a.heartbeat.Status()
}

// ===== M3 表格/BOM diff API =====

// SpreadDiffForTab 两版 CSV diff（keyHeaders 逗号分隔；空 = 全列）
func (a *App) SpreadDiffForTab(oldCSV, newCSV, keyHeaders string) (string, error) {
	oldT, err := spread.ParseCSV(oldCSV)
	if err != nil {
		return "", fmt.Errorf("old: %w", err)
	}
	newT, err := spread.ParseCSV(newCSV)
	if err != nil {
		return "", fmt.Errorf("new: %w", err)
	}
	keys := []string{}
	for _, k := range strings.Split(keyHeaders, ",") {
		if strings.TrimSpace(k) != "" {
			keys = append(keys, strings.TrimSpace(k))
		}
	}
	changes := spread.DiffBOM(oldT, newT, keys)
	return spread.RenderDiff(changes), nil
}

// SpreadXlsxReadForTab F4.3：读 xlsx 文件（第一个工作表）为 CSV 文本（前端展示/diff 复用 CSV 路径）
func (a *App) SpreadXlsxReadForTab(path string) (string, error) {
	t, err := spread.ReadXLSX(path)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString(strings.Join(t.Headers, ","))
	b.WriteString("\n")
	for _, row := range t.Rows {
		b.WriteString(strings.Join(row, ","))
		b.WriteString("\n")
	}
	return b.String(), nil
}

// SpreadXlsxWriteForTab F4.3：CSV 文本写为 xlsx 文件（返回落盘路径）
func (a *App) SpreadXlsxWriteForTab(csvText, path string) error {
	t, err := spread.ParseCSV(csvText)
	if err != nil {
		return err
	}
	return spread.WriteXLSX(t, path)
}

// ===== M4 OTA API =====

// CurrentAppVersion 当前版本（发版时更新）
const CurrentAppVersion = "0.2.0"

// OTAClientForTab 构造 OTA 客户端（manifest URL 取环境变量 NEXA_OTA_URL，未设置报错）
// bridgeFor 每 tab 一个 AGUIBridge（帧带 threadId=tabID，桌面 Wails 与云宿主 SSE 同源广播）
func (a *App) bridgeFor(tabID string) *agent.AGUIBridge {
	a.aguiMu.Lock()
	defer a.aguiMu.Unlock()
	if b, ok := a.aguiBridges[tabID]; ok {
		return b
	}
	tab := tabID
	if tab == "" {
		tab = "tab"
	}
	runID := "run-" + tab + "-" + time.Now().Format("150405.000")
	b := agent.NewAGUIBridge(tab, runID, func(frame string) {
		runtime.EventsEmit(a.ctx, "agui:frame", frame)
		if a.aguiReg != nil {
			a.aguiReg.HubFor(tab).Publish(frame)
		}
	})
	a.aguiBridges[tabID] = b
	return b
}

func (a *App) otaClient() (*ota.Client, error) {
	url := os.Getenv("NEXA_OTA_URL")
	if url == "" {
		return nil, fmt.Errorf("OTA not configured (set NEXA_OTA_URL)")
	}
	c := ota.NewClient(url, CurrentAppVersion)
	c.Token = os.Getenv("NEXA_OTA_TOKEN") // 私有仓库 release asset 可选令牌
	return c, nil
}

// CheckUpdateForTab 检查更新；返回 nil 表示已是最新
// ===== 本地账号体系（注册/登录/权限管控；首个注册用户为管理员）=====

// AccountStatusForTab 账号体系状态：initialized（已有账号）/ loggedIn / user / role。
func (a *App) AccountStatusForTab() map[string]any {
	n := 0
	if a.accounts != nil {
		if c, err := a.accounts.Count(); err == nil { n = c }
	}
	role := ""
	if a.acctUser != "" {
		if us, err := a.accounts.List(); err == nil {
			for _, u := range us {
				if u.Name == a.acctUser { role = u.Role; break }
			}
		}
	}
	return map[string]any{
		"initialized": n > 0,
		"loggedIn":    a.acctUser != "",
		"user":        a.acctUser,
		"role":        role,
	}
}

// AccountRegisterForTab 注册新账号。首个用户自动 admin。
func (a *App) AccountRegisterForTab(name, displayName, password string) (map[string]any, error) {
	if a.accounts == nil { return nil, errors.New("account store not ready") }
	u, err := a.accounts.Register(name, displayName, password)
	if err != nil { return nil, err }
	a.acctUser = u.Name // 注册即登录
	return map[string]any{"id": u.ID, "name": u.Name, "displayName": u.DisplayName, "role": u.Role}, nil
}

// AccountLoginForTab 登录。
func (a *App) AccountLoginForTab(name, password string) (map[string]any, error) {
	if a.accounts == nil { return nil, errors.New("account store not ready") }
	u, err := a.accounts.Login(name, password)
	if err != nil { return nil, err }
	a.acctUser = u.Name
	return map[string]any{"id": u.ID, "name": u.Name, "displayName": u.DisplayName, "role": u.Role}, nil
}

// AccountLogoutForTab 登出。
func (a *App) AccountLogoutForTab() { a.acctUser = "" }

// AccountListForTab 账号清单（脱敏）。
func (a *App) AccountListForTab() ([]account.User, error) {
	if a.accounts == nil { return []account.User{}, nil }
	us, err := a.accounts.List()
	if err != nil { return []account.User{}, nil }
	return us, nil
}

// callerRole 当前登录用户角色（内部辅助）。
func (a *App) callerRole() string {
	if a.acctUser == "" || a.accounts == nil { return "" }
	if us, err := a.accounts.List(); err == nil {
		for _, u := range us {
			if u.Name == a.acctUser { return u.Role }
		}
	}
	return ""
}

// AccountChangePasswordForTab 自助改密（当前登录用户）。
func (a *App) AccountChangePasswordForTab(oldPw, newPw string) error {
	if a.accounts == nil { return errors.New("account store not ready") }
	if a.acctUser == "" { return errors.New("not signed in") }
	// 找到当前用户 ID
	if us, err := a.accounts.List(); err == nil {
		for _, u := range us {
			if u.Name == a.acctUser { return a.accounts.ChangePassword(u.ID, oldPw, newPw) }
		}
	}
	return errors.New("user not found")
}

// AccountResetPasswordForTab 管理员重置任意账号密码。
func (a *App) AccountResetPasswordForTab(id, newPw string) error {
	if a.accounts == nil { return errors.New("account store not ready") }
	if a.callerRole() != "admin" { return errors.New("admin role required") }
	return a.accounts.ResetPassword(id, newPw)
}

// AccountDeleteForTab 管理员删除账号（不能删自己，保证至少一个 admin 存活）。
func (a *App) AccountDeleteForTab(id string) error {
	if a.accounts == nil { return errors.New("account store not ready") }
	if a.callerRole() != "admin" { return errors.New("admin role required") }
	// 不能删自己
	if us, err := a.accounts.List(); err == nil {
		for _, u := range us {
			if u.ID == id && u.Name == a.acctUser { return errors.New("cannot delete yourself") }
		}
	}
	return a.accounts.Delete(id)
}

// AccountSetDisabledForTab 启停账号（管理员操作；Go 侧校验操作者必须是 admin）。
func (a *App) AccountSetDisabledForTab(id string, disabled bool) error {
	if a.accounts == nil { return errors.New("account store not ready") }
	// 安全红线：高危绑定 Go 侧强制校验操作者角色
	role := ""
	if us, err := a.accounts.List(); err == nil {
		for _, u := range us {
			if u.Name == a.acctUser { role = u.Role; break }
		}
	}
	if role != "admin" { return errors.New("admin role required") }
	return a.accounts.SetDisabled(id, disabled)
}

// AppVersionForTab 当前应用版本（About 面板显示 + OTA 对账）
func (a *App) AppVersionForTab() string {
	return CurrentAppVersion
}

func (a *App) CheckUpdateForTab() (*ota.Manifest, error) {
	c, err := a.otaClient()
	if err != nil {
		return nil, err
	}
	return c.Check(context.Background())
}

// ApplyUpdateForTab 下载并替换当前 exe（重启后生效）。
// 签名校验：manifest 带 Signature 必须验签通过；NEXA_OTA_REQUIRE_SIG=1 时无签名直接拒绝。
// 公钥：NEXA_OTA_PUBKEY（文件路径）或 NEXA_OTA_PUBKEY_INLINE（内容）。
func (a *App) ApplyUpdateForTab(m *ota.Manifest) (string, error) {
	if m == nil {
		return "", errors.New("no update manifest")
	}
	c, err := a.otaClient()
	if err != nil {
		return "", err
	}
	pub := ""
	if p := os.Getenv("NEXA_OTA_PUBKEY"); p != "" {
		b, err := os.ReadFile(p)
		if err != nil {
			return "", err
		}
		pub = string(b)
	} else if p := os.Getenv("NEXA_OTA_PUBKEY_INLINE"); p != "" {
		pub = p
	}
	requireSig := os.Getenv("NEXA_OTA_REQUIRE_SIG") == "1"
	if err := c.ApplyVerified(context.Background(), *m, pub, requireSig); err != nil {
		return "", err
	}
	return "update applied, restart to take effect", nil
}

// RestartForTab 退出进程（OTA 应用后由用户/前端触发重启；配合 cmd start 拉起新实例）。
func (a *App) RestartForTab() {
	exe, err := os.Executable()
	if err == nil {
		_ = exec.Command("cmd", "/c", "start", "", exe).Start()
	}
	os.Exit(0)
}

// ===== M4 打磨：子智能体 API =====

// RunSubagentForTab 在独立子会话里跑一个子智能体（prompt 前缀 + 任务），返回最后回复
func (a *App) RunSubagentForTab(parentTabID, name, prompt, task string) (string, error) {
	res, err := a.loop.RunSubagent(context.Background(), a.dataDir, parentTabID, agent.SubagentDef{
		Name:   name,
		Prompt: prompt,
	}, task)
	if err != nil {
		return "", err
	}
	if len(res.Replies) == 0 {
		return "", fmt.Errorf("no assistant reply in subagent %s", name)
	}
	return res.Replies[len(res.Replies)-1], nil
}

// ===== M3 打磨：日报导出 =====

// ExportReportForTab 导出某日日报为 HTML（dataDir/reports/），返回文件路径
func (a *App) ExportReportForTab(day string) (string, error) {
	if a.daily == nil {
		return "", fmt.Errorf("daily store not ready")
	}
	r, err := a.daily.GetReport(day)
	if err != nil {
		return "", err
	}
	return daily.ExportHTML(r, filepath.Join(a.dataDir, "reports"))
}

// ===== F5.3 遥测（纯本地，默认关） =====

// TelemetryStatusForTab 当前统计快照
func (a *App) TelemetryStatusForTab() telemetry.Summary {
	if a.tele == nil {
		return telemetry.Summary{ByName: map[string]int64{}, ByDay: map[string]int64{}}
	}
	return a.tele.Snapshot()
}

// TelemetrySetEnabledForTab 开关
func (a *App) TelemetrySetEnabledForTab(on bool) error {
	if a.tele == nil {
		return errors.New("telemetry not initialized")
	}
	return a.tele.SetEnabled(on)
}

// TelemetryResetForTab 清空统计
func (a *App) TelemetryResetForTab() error {
	if a.tele == nil {
		return errors.New("telemetry not initialized")
	}
	return a.tele.Reset()
}

// TelemetryExportForTab 导出统计 CSV 到 dataDir/telemetry-export.csv，返回路径与行数
func (a *App) TelemetryExportForTab() (string, int, error) {
	if a.tele == nil {
		return "", 0, errors.New("telemetry not initialized")
	}
	path := filepath.Join(a.dataDir, "telemetry-export.csv")
	rows, err := a.tele.ExportCSV(path)
	if err != nil {
		return "", 0, err
	}
	return path, rows, nil
}

// allowChats NEXA_FEISHU_ALLOW 环境变量（逗号分隔 chat_id；"*" 全放行；空 = 拒绝所有）
func allowChats() []string {
	v := strings.TrimSpace(os.Getenv("NEXA_FEISHU_ALLOW"))
	if v == "" {
		return nil
	}
	parts := strings.Split(v, ",")
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// TranslateTextForTab 单模型翻译（默认渠道）
func (a *App) TranslateTextForTab(text, targetLang string) (string, error) {
	if a.loop == nil || a.loop.TT == nil {
		return "", fmt.Errorf("translator not configured")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	return a.loop.TT.Translate(ctx, text, targetLang)
}

// ParallelTranslateForTab F4.6 多模型并译（前端面板用）：providers 空 = 全部有 key 渠道
func (a *App) ParallelTranslateForTab(text, targetLang string, providers []string, glossary map[string]string) string {
	if a.loop == nil || a.loop.TT == nil {
		return "translator not configured"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()
	var g translate.Glossary
	if len(glossary) > 0 {
		g = translate.Glossary(glossary)
	}
	rs := a.loop.TT.TranslateParallel(ctx, text, targetLang, providers, g)
	var b strings.Builder
	b.WriteString("Parallel translation results:\n")
	for _, r := range rs {
		if r.Err != "" {
			b.WriteString("- " + r.ProviderID + ": FAILED (" + r.Err + ")\n")
		} else {
			b.WriteString("- " + r.ProviderID + ": " + r.Text + "\n")
		}
	}
	if out, err := translate.FirstSuccess(rs); err == nil {
		b.WriteString("\nRecommended:\n" + out)
	}
	return b.String()
}
