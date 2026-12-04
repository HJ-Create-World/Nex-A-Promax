import { useCallback, useEffect, useRef, useState } from "react";
import "./App.css";
import * as App from "../wailsjs/go/main/App";
import { EventsOn } from "../wailsjs/runtime/runtime";
import { agent, provider } from "../wailsjs/go/models";
import { WorkspaceBar } from "./components/WorkspaceBar";
import { SettingsDrawer } from "./components/SettingsDrawer";
import { Onboarding } from "./components/Onboarding";
import { useI18n } from "./i18n";
import { useTheme } from "./theme";
import { CitationChips } from "./components/CitationChips";
import { Markdown } from "./components/Markdown";
import { SearchOverlay } from "./components/SearchOverlay";
import { ExportSessionForTab } from "../wailsjs/go/main/App";
import { SpreadPanel } from "./components/SpreadPanel";
import { TranslatePanel } from "./components/TranslatePanel";
import { KnowledgePanel } from "./components/KnowledgePanel";
import { DailyPanel } from "./components/DailyPanel";
import { Icon } from "./components/Icon"
import { LoginGate } from "./components/LoginGate";
import type { IconName } from "./components/Icon";
import { PageBoundary } from "./components/PageBoundary";

type View = { messages: agent.Message[]; streaming: string };
type Page = "coding" | "logs" | "bom" | "translate" | "ppt" | "kb" | "meeting" | "daily";

function PlaceholderPage(props: { icon: string; title: string; desc: string; onBack: () => void }) {
  const { t } = useI18n();
  return (
    <div className="page-empty">
      <div className="page-empty-icon"><Icon name={props.icon as IconName} size={28} /></div>
      <h2>{props.title}</h2>
      <p>{props.desc}</p>
      <button className="mini" onClick={props.onBack}><Icon name="back" /> {t("page.back")}</button>
    </div>
  );
}

export default function AppRoot() {
  const { t, lang, setLang } = useI18n();
  const { theme, setTheme } = useTheme();
  const [tabs, setTabs] = useState<agent.Tab[]>([]);
  const [activeId, setActiveId] = useState("");
  const [views, setViews] = useState<Record<string, View>>({});
  const [input, setInput] = useState("");
  const [busy, setBusy] = useState(false);
  const [collapsed, setCollapsed] = useState<Record<string, boolean>>({});
  const [auth, setAuth] = useState<{ user: string; role: string } | null>(null);
  const [showSettings, setShowSettings] = useState(false);
  const [showOnboard, setShowOnboard] = useState(false);
  const [tabUsage, setTabUsage] = useState<Record<string, { in: number; out: number }>>({});
  const [effort, setEffort] = useState("");
  const [plannerId, setPlannerId] = useState("");
  const [floor, setFloor] = useState("");
  const [ctx, setCtx] = useState<{chars: number; approxTokens: number; messages: number; toolCalls: number} | null>(null);
  const [providers, setProviders] = useState<provider.ProviderConfig[]>([]);
  const [hasKey, setHasKey] = useState<Record<string, boolean>>({});
  const [defaultId, setDefaultId] = useState("");
  const [err, setErr] = useState("");
  const bottomRef = useRef<HTMLDivElement>(null);

  const activeView = views[activeId];
  const messages = activeView?.messages ?? [];

  const [approvals, setApprovals] = useState<{id: string; toolName: string; toolInput: string; provider: string}[]>([]);
  const [subOpen, setSubOpen] = useState(false);
  const [subName, setSubName] = useState("");
  const [subTask, setSubTask] = useState("");
  const [subBusy, setSubBusy] = useState(false);
  const [renamingId, setRenamingId] = useState<string>("");
  const [renameDraft, setRenameDraft] = useState("");
const [showSearch, setShowSearch] = useState(false);
  const [page, setPage] = useState<Page>("coding");

  const runSubagent = async () => {
    if (!subName.trim() || !subTask.trim() || subBusy) return;
    setSubBusy(true);
    try {
      const reply = await (App.RunSubagentForTab as unknown as (p: string, n: string, pr: string, t: string) => Promise<string>)(activeId, subName.trim(), "", subTask.trim());
      setViews((vs) => {
        const view = vs[activeId]; if (!view) return vs;
        return { ...vs, [activeId]: { ...view, streaming: (view.streaming ? view.streaming + "\n" : "") + "[subagent:" + subName.trim() + "] " + reply } };
      });
      setSubOpen(false); setSubName(""); setSubTask("");
    } catch (e) { setErr(String(e)); }
    setSubBusy(false);
  };

  const changeEffort = async (e: string) => {
    setEffort(e);
    if (!activeId) return;
    try {
      await (App.SetEffortForTab as unknown as (id: string, eff: string) => Promise<void>)(activeId, e);
    } catch (err) { setErr(String(err)); }
  };

  const exportSession = async () => {
    if (!activeId) return;
    try {
      const p = await (ExportSessionForTab as unknown as (id: string) => Promise<string>)(activeId);
      setErr(t("app.exported") + p);
    } catch (err) { setErr(String(err)); }
  };

  const changePlanner = async (pid: string) => {
    setPlannerId(pid);
    if (!activeId) return;
    try {
      await (App.SetPlannerForTab as unknown as (id: string, pid: string) => Promise<void>)(activeId, pid);
    } catch (err) { setErr(String(err)); }
  };

  const refreshCtx = async () => {
    if (!activeId) return;
    try {
      const s = await (App.ContextStatsForTab as unknown as (id: string) => Promise<{chars: number; approxTokens: number; messages: number; toolCalls: number}>)(activeId);
      setCtx(s);
    } catch { /* ignore */ }
  };
  useEffect(() => { void refreshCtx(); }, [activeId, messages.length]);

  // 快捷键：Ctrl+, 设置 / Ctrl+K 全局搜索 / Ctrl+T 新建会话
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.ctrlKey && !e.altKey && !e.shiftKey && (e.key === "," || e.code === "Comma")) {
        e.preventDefault();
        setShowSettings((v) => !v);
      } else if (e.ctrlKey && !e.altKey && !e.shiftKey && (e.key === "k" || e.key === "K")) {
        e.preventDefault();
        setShowSearch(true);
      } else if (e.ctrlKey && !e.altKey && !e.shiftKey && (e.key === "t" || e.key === "T")) {
        e.preventDefault();
        void newTab();
      } else if (e.key === "Escape") {
        setShowSearch(false);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
    // newTab 闭包依赖 tabs.length 命名会话；空依赖会让快捷键拿到旧 tabs——容忍（仅影响默认命名）
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const changeFloor = async (f: string) => {
    setFloor(f);
    if (!activeId) return;
    try {
      await (App.SetQualityFloorForTab as unknown as (id: string, f: string) => Promise<void>)(activeId, f);
    } catch (err) { setErr(String(err)); }
  };

  const decideApproval = async (requestId: string, allow: boolean) => {
    setApprovals((qs) => qs.filter((q) => q.id !== requestId));
    (App.SetApprovalDecisionForTab as unknown as (id: string, a: boolean, r: string) => boolean)(requestId, allow, allow ? "" : "denied by user");
  };

  const commitRename = useCallback(async (tabId: string) => {
    const title = renameDraft.trim();
    setRenamingId("");
    if (!title) return;
    try {
      await (App.RenameTabForTab as unknown as (id: string, t: string) => Promise<void>)(tabId, title);
      setTabs((ts) => ts.map((t) => (t.id === tabId ? Object.assign({}, t, { title }) : t)));
    } catch (e) { setErr(String(e)); }
  }, [renameDraft]);

  const rewindTo = useCallback(async (tabId: string, lineIndex: number) => {
    try {
      await (App.RewindTabToPointForTab as unknown as (t: string, i: number) => Promise<void>)(tabId, lineIndex);
      setViews((vs) => {
        const view = vs[tabId]; if (!view) return vs;
        const msgs = view.messages.slice(0, lineIndex + 1); // user 消息保留，其后的 assistant/工具消息移除
        return { ...vs, [tabId]: { ...view, messages: msgs, streaming: "" } };
      });
    } catch (e) { setErr(String(e)); }
  }, []);

  const refresh = useCallback(async (tabId: string) => {
    try {
      const msgs = await App.GetMessagesForTab(tabId);
      setViews((vs) => ({ ...vs, [tabId]: { ...(vs[tabId] ?? { streaming: "" }), messages: msgs, streaming: "" } }));
    } catch (e) { setErr(String(e)); }
  }, []);

  const init = useCallback(async () => {
    try {
      let list = await App.ListTabsForTab();
      if (list.length === 0) {
        const t = await App.CreateTabForTab("Session 1");
        list = [t];
        setViews({ [t.id]: { messages: [], streaming: "" } });
      } else {
        const v: Record<string, View> = {};
        for (const t of list) {
          const msgs = await App.GetMessagesForTab(t.id);
          v[t.id] = { messages: msgs, streaming: "" };
        }
        setViews(v);
      }
      setTabs(list);
      const act = list.find((t) => t.active) ?? list[0];
      setActiveId(act.id);

      EventsOn("agent:text_delta", (e: any) => {
        setViews((vs) => {
          const view = vs[e.tabId]; if (!view) return vs;
          return { ...vs, [e.tabId]: { ...view, streaming: view.streaming + (e.text ?? "") } };
        });
      });
      EventsOn("agent:tool_call", (e: any) => {
        setViews((vs) => {
          const view = vs[e.tabId]; if (!view) return vs;
          const tag = e.phase === "start"
            ? `[tool] ${e.name} ${e.arguments ?? ""}\n`
            : `↳ done\n`;
          return { ...vs, [e.tabId]: { ...view, streaming: view.streaming + tag } };
        });
      });
      EventsOn("agent:turn_done", (e: any) => {
        setBusy(false);
        if (e.usage) {
          const u = e.usage;
          setTabUsage((us) => {
            const prev = us[e.tabId] ?? { in: 0, out: 0 };
            return { ...us, [e.tabId]: { in: prev.in + (u.input ?? 0), out: prev.out + (u.output ?? 0) } };
          });
        }
        if (e.error) setErr(String(e.error));
        void refresh(e.tabId);
      });
      EventsOn("agent:error", (e: any) => {
        setBusy(false);
        setErr(e.error_text ?? "unknown error");
      });
      EventsOn("approval:request", (e: any) => {
        setApprovals((qs) => [...qs, { id: e.id, toolName: e.toolName ?? "", toolInput: JSON.stringify(e.toolInput ?? ""), provider: e.provider ?? "" }]);
      });

      const ps = await App.ListProviders();
      setProviders(ps);
      const hk: Record<string, boolean> = {};
      for (const p of ps) hk[p.id] = await App.HasProviderKeyForTab(p.id);
      setHasKey(hk);
      const d = await App.DefaultProviderForTab();
      setDefaultId(d.id);
      // F6.5 onboarding：首次启动且无任何 key 时弹出（登录后才评估，避免盖在登录门上）
      if (auth !== null && !localStorage.getItem("nexa.onboarded") && !Object.values(hk).some(Boolean)) {
        setShowOnboard(true);
      }
    } catch (e) { setErr(String(e)); }
  }, [refresh, auth]);

  useEffect(() => { void init(); }, [init, auth]);

  async function submit() {
    if (!input.trim() || busy || !activeId) return;
    const text = input;
    setInput(""); setBusy(true); setErr("");
    setViews((vs) => {
      const v = vs[activeId] ?? { messages: [], streaming: "" };
      const m = new agent.Message({ id: "local-" + Date.now(), role: "user", content: text, createdAt: new Date().toISOString() });
      return { ...vs, [activeId]: { ...v, messages: [...v.messages, m] } };
    });
    try {
      await App.SubmitRemoteTab(activeId, text);
    } catch (e) {
      setBusy(false); setErr(String(e));
    }
  }

  async function newTab() {
    const t = await App.CreateTabForTab(`Session ${tabs.length + 1}`);
    setTabs((ts) => [...ts.map((x) => x), t]);
    setActiveId(t.id);
    setViews((vs) => ({ ...vs, [t.id]: { messages: [], streaming: "" } }));
  }

  async function closeTab(id: string) {
    await App.CloseTabWithPolicy(id);
    const rest = await App.ListTabsForTab();
    setTabs(rest);
    if (activeId === id) setActiveId(rest[0]?.id ?? "");
    if (!rest.find((t) => t.id === id)) {
      setViews((vs) => { const n = { ...vs }; delete n[id]; return n; });
    }
  }

  async function refreshProviderState() {
    const ps = await App.ListProviders();
    setProviders(ps);
    const hk: Record<string, boolean> = {};
    for (const p of ps) hk[p.id] = await App.HasProviderKeyForTab(p.id);
    setHasKey(hk);
    const d = await App.DefaultProviderForTab();
    setDefaultId(d.id);
  }

  useEffect(() => { bottomRef.current?.scrollIntoView({ behavior: "smooth" }); }, [messages.length, activeView?.streaming]);

  if (auth === null) {
    return <LoginGate onAuthed={(user, role) => setAuth({ user, role })} />;
  }
  return (
    <div className="app">
      <aside className="sidebar">
        <div className="brand">Nex-A-Promax</div>
        <nav className="navgroups">
          <div className={"navgroup" + (collapsed.dev ? " folded" : "")}>
            <div className="navgrouptitle" role="button" tabIndex={0} onClick={() => setCollapsed((c) => ({ ...c, dev: !c.dev }))}><span className="navdot" />{t("nav.dev", "智能研发")}<span className={"navchev" + (collapsed.dev ? " closed" : "")}><Icon name="chev" /></span></div>
            <button className={"navitem" + (page === "coding" ? " on" : "")} onClick={() => setPage("coding")}><Icon name="terminal" /> {t("nav.coding")}</button>
            <button className={"navitem" + (page === "logs" ? " on" : "")} onClick={() => setPage("logs")}><Icon name="pulse" /> {t("nav.logs")}</button>
          </div>
          <div className={"navgroup" + (collapsed.tools ? " folded" : "")}>
            <div className="navgrouptitle" role="button" tabIndex={0} onClick={() => setCollapsed((c) => ({ ...c, tools: !c.tools }))}><span className="navdot" />{t("nav.tools", "效率工具")}<span className={"navchev" + (collapsed.tools ? " closed" : "")}><Icon name="chev" /></span></div>
            <button className={"navitem" + (page === "bom" ? " on" : "")} onClick={() => setPage("bom")}><Icon name="table" /> {t("nav.bom")}</button>
            <button className={"navitem" + (page === "translate" ? " on" : "")} onClick={() => setPage("translate")}><Icon name="lang" /> {t("nav.translate")}</button>
            <button className={"navitem" + (page === "ppt" ? " on" : "")} onClick={() => setPage("ppt")}><Icon name="slides" /> {t("nav.ppt")}</button>
          </div>
          <div className={"navgroup" + (collapsed.office ? " folded" : "")}>
            <div className="navgrouptitle" role="button" tabIndex={0} onClick={() => setCollapsed((c) => ({ ...c, office: !c.office }))}><span className="navdot" />{t("nav.office", "智慧办公")}<span className={"navchev" + (collapsed.office ? " closed" : "")}><Icon name="chev" /></span></div>
            <button className={"navitem" + (page === "kb" ? " on" : "")} onClick={() => setPage("kb")}><Icon name="book" /> {t("nav.kb")}</button>
            <button className={"navitem" + (page === "meeting" ? " on" : "")} onClick={() => setPage("meeting")}><Icon name="note" /> {t("nav.meeting")}</button>
          </div>
          <div className={"navgroup" + (collapsed.insight ? " folded" : "")}>
            <div className="navgrouptitle" role="button" tabIndex={0} onClick={() => setCollapsed((c) => ({ ...c, insight: !c.insight }))}><span className="navdot" />{t("nav.insight", "行业洞察")}<span className={"navchev" + (collapsed.insight ? " closed" : "")}><Icon name="chev" /></span></div>
            <button className={"navitem" + (page === "daily" ? " on" : "")} onClick={() => setPage("daily")}><Icon name="news" /> {t("nav.daily")}</button>
          </div>
        </nav>
        <div className="sidebarfoot">
          {auth && (
            <span className="userchip" title={auth.role}>
              <Icon name="user" size={13} /> {auth.user}
              <button className="navfoot" title={t("acct.logout")} aria-label="logout" onClick={() => { void (App.AccountLogoutForTab as unknown as () => Promise<void>)(); setAuth(null); }}><Icon name="close" size={12} /></button>
            </span>
          )}
          <button className="navfoot" title="Ctrl+," aria-label="settings" onClick={() => setShowSettings((s) => !s)}><Icon name="gear" /></button>
          <button className="navfoot" onClick={() => setTheme(theme === "dark" ? "light" : "dark")}><Icon name={theme === "dark" ? "sun" : "moon"} /></button>
          <button className="navfoot" onClick={() => setLang(lang === "en" ? "zh-CN" : "en")}>{lang === "en" ? "中" : "EN"}</button>
        </div>
      </aside>
      <main className="main">
        {page === "coding" && (<div className="chat">
          <WorkspaceBar />
          <div className="tabstrip">
            {tabs.map((t) => (
              <div key={t.id} className={"tabitem" + (t.id === activeId ? " on" : "")}
                onClick={() => { void App.ActivateTabForTab(t.id).then(() => setActiveId(t.id)); }}
                onDoubleClick={(e) => { e.stopPropagation(); setRenamingId(t.id); setRenameDraft(t.title); }}>
                {renamingId === t.id ? (
                  <input
                    className="rename-input"
                    autoFocus
                    value={renameDraft}
                    onChange={(e) => setRenameDraft(e.target.value)}
                    onBlur={() => void commitRename(t.id)}
                    onKeyDown={(e) => { if (e.key === "Enter") void commitRename(t.id); if (e.key === "Escape") setRenamingId(""); }}
                    onClick={(e) => e.stopPropagation()}
                  />
                ) : (
                <span className="tabtitle">{t.title}</span>
                )}
                <button className="tabclose" onClick={(e) => { e.stopPropagation(); void closeTab(t.id); }}>×</button>
              </div>
            ))}
          </div>
          <header className="chathead">
          <span className="modelbadge">
            {(() => { const p = providers.find((p) => p.id === defaultId); return p ? p.model : "no model"; })()}
          </span>
          {ctx && ctx.approxTokens > 0 && (
            <span className="modelbadge dim" title={"~" + ctx.approxTokens + " tokens / " + ctx.messages + " msgs / " + ctx.toolCalls + " tool calls"}>
              ctx ~{(ctx.approxTokens / 1000).toFixed(1)}k
            </span>
          )}
          {ctx && ctx.messages >= 150 && ctx.messages < 200 && (
            <span className="modelbadge" title={t("app.compactSoonTip", "Older messages will be summarized automatically at 200 messages")}>
              {t("app.compactSoon", "compact soon")}
            </span>
          )}
          <span className="headspacer" />
          <select className="effortsel" value={floor} onChange={(e) => void changeFloor(e.target.value)} title={t("app.tipQualityFloor", "Quality floor")}>
            <option value="">floor: off</option>
            <option value="standard">floor: standard</option>
            <option value="delivery">floor: delivery</option>
          </select>
          <select className="effortsel" value={plannerId} onChange={(e) => void changePlanner(e.target.value)} title={t("app.tipPlanner", "Planner model")}>
            <option value="">planner: off</option>
            {providers.map((p) => <option key={p.id} value={p.id}>planner: {p.name || p.id}</option>)}
          </select>
          <select className="effortsel" value={effort} onChange={(e) => void changeEffort(e.target.value)} title={t("app.tipEffort", "Reasoning effort")}>
            <option value="">effort: default</option>
            <option value="minimal">minimal</option>
            <option value="low">low</option>
            <option value="medium">medium</option>
            <option value="high">high</option>
            <option value="max">max</option>
          </select>
          {(() => { const u = tabUsage[activeId]; return u && (u.in + u.out) > 0 ? (
            <span className="tokbadge" title="input / output tokens (this session)">
              {u.in >= 1000 ? (u.in / 1000).toFixed(1) + "k" : u.in} / {u.out >= 1000 ? (u.out / 1000).toFixed(1) + "k" : u.out}
            </span>
          ) : null; })()}
          <button className="ghostbtn" title={t("app.exportTip")} onClick={() => void exportSession()}>{t("app.export")}</button>
          <button className="ghostbtn" onClick={() => void newTab()}>{t("app.newSession")}</button>
          <button className="ghostbtn" title={t("app.searchTip")} onClick={() => setShowSearch(true)}>{t("app.search")}</button>
        </header>
        <div className="msgs">
          {messages.length === 0 && !activeView?.streaming && (
            <div className="empty">
              <h3>{t("app.startConversation")}</h3>
              <p>{t("app.byokHint")}</p>
              {hasKey[defaultId]
                ? <p className="dim">{t("app.modelReady")} {providers.find((p) => p.id === defaultId)?.model ?? "unknown"}</p>
                : <p className="dim">{t("app.noKeyYet")}</p>}
            </div>
          )}
          {messages.map((m, i) => (
            <div key={m.id + "-" + i} className={"msg " + m.role}>
              <div className="bubble">
                {m.role === "assistant" && m.content
                  ? <Markdown text={m.content} />
                  : (m.content || (m.toolCalls && m.toolCalls.length ? "(tool use)" : ""))}
                {m.role === "assistant" && m.content && <CitationChips tabId={activeId} text={m.content} />}
                {m.role === "assistant" && m.content && !busy && (
                  <button
                    className="rewind-btn"
                    title={t("app.copyTip")}
                    onClick={() => { void navigator.clipboard.writeText(m.content); setErr(t("app.copied")); }}
                  ><Icon name="copy" size={12} /></button>
                )}
                {m.role === "user" && !busy && (
                  <button
                    className="rewind-btn"
                    title={t("app.rewindTip")}
                    onClick={() => void rewindTo(activeId, i)}
                  ><Icon name="back" size={12} /></button>
                )}
              </div>
            </div>
          ))}
          {activeView?.streaming ? (
            <div className="msg assistant"><div className="bubble streaming">{activeView.streaming}</div></div>
          ) : null}
          <div ref={bottomRef} />
        </div>
        {approvals.length > 0 && (
          <div className="approvalbar">
            {approvals.map((q) => (
              <div key={q.id} className="approvalcard">
                <div className="approvaltitle"><Icon name="lock" size={13} /> {t("app.approvalRequired")}: <b>{q.toolName}</b></div>
                <div className="approvalinput">{q.toolInput.slice(0, 200)}</div>
                <div className="approvalrow">
                  <button className="btn-allow" onClick={() => void decideApproval(q.id, true)}>{t("app.allow")}</button>
                  <button className="btn-deny" onClick={() => void decideApproval(q.id, false)}>{t("app.deny")}</button>
                </div>
              </div>
            ))}
          </div>
        )}
        {err && <div className="errbar"><Icon name="warn" size={13} /> {err}</div>}
        {subOpen && (
          <div className="subpanel">
            <input placeholder={t("sub.namePh", "agent name")} value={subName} onChange={(e) => setSubName(e.target.value)} />
            <input placeholder={t("sub.taskPh", "task for the subagent")} value={subTask} onChange={(e) => setSubTask(e.target.value)}
              onKeyDown={(e) => { if (e.key === "Enter") void runSubagent(); }} />
            <button className="mini" onClick={() => void runSubagent()} disabled={subBusy}>{subBusy ? t("sub.running", "Running…") : t("sub.run", "Run")}</button>
            <button className="mini" onClick={() => setSubOpen(false)}>×</button>
          </div>
        )}
        <div className="composer">
          <div className="composerbox">
            <textarea
              value={input}
              placeholder={busy ? t("app.busyPh", "Agent is working…") : t("app.inputPh", "Message the agent… (Enter to send, Shift+Enter for newline)")}
              onChange={(e) => setInput(e.target.value)}
              onKeyDown={(e) => { if (e.key === "Enter" && !e.shiftKey) { e.preventDefault(); void submit(); } }}
              disabled={busy}
            />
            <div className="composertools">
              <button className={"toolchip" + (subOpen ? " on" : "")} title={t("app.tipSubagent", "Run a subagent")} onClick={() => setSubOpen((s) => !s)} disabled={busy}><Icon name="bot" size={13} /> {t("app.subagent", "Subagent")}</button>
              <span className="ct-flex" />
              <span className="ct-hint">{input.length > 0 ? input.length + " chars" : ""}</span>
              {busy
                ? <button className="btn-send stop" onClick={() => void App.CancelJobForTab(activeId)}>{t("app.stop")}</button>
                : <button className="btn-send" onClick={() => void submit()} disabled={!input.trim()}>{t("app.send")}</button>}
            </div>
          </div>
        </div></div>)}
        {page === "logs" && <PlaceholderPage icon="pulse" title={t("nav.logs")} desc={t("page.logsDesc")} onBack={() => setPage("coding")} />}
        {page === "bom" && <PageBoundary><SpreadPanel /></PageBoundary>}
        {page === "translate" && <PageBoundary><TranslatePanel /></PageBoundary>}
        {page === "ppt" && <PlaceholderPage icon="slides" title={t("nav.ppt")} desc={t("page.pptDesc")} onBack={() => setPage("coding")} />}
        {page === "kb" && <PageBoundary><KnowledgePanel /></PageBoundary>}
        {page === "meeting" && <PlaceholderPage icon="note" title={t("nav.meeting")} desc={t("page.meetingDesc")} onBack={() => setPage("coding")} />}
        {page === "daily" && <PageBoundary><DailyPanel /></PageBoundary>}
      </main>
      {showSettings && (
        <SettingsDrawer
          providers={providers}
          hasKey={hasKey}
          defaultId={defaultId}
          authRole={auth?.role ?? ""}
          authUser={auth?.user ?? ""}
          onClose={() => setShowSettings(false)}
          onChanged={() => void refreshProviderState()}
        />
      )}
      {showSearch && activeId && (
        <SearchOverlay
          tabId={activeId}
          onClose={() => setShowSearch(false)}
          onJump={(tid) => { if (tid !== activeId) void App.ActivateTabForTab(tid).then(() => setActiveId(tid)); }}
        />
      )}
      {showOnboard && (
        <Onboarding
          providers={providers}
          hasKey={hasKey}
          onDone={() => { setShowOnboard(false); void refreshProviderState(); }}
        />
      )}
    </div>
  );
}
