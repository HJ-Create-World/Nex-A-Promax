import { useEffect, useRef, useState } from "react";
import type { ChatMessage, ProviderConfig, StreamEvt, Tab } from "../wailsjs/go/models";

const go = () => (window as any).go.main.App;

type View = { tabId: string; messages: ChatMessage[]; streaming: string };

export default function AppRoot() {
  const [tabs, setTabs] = useState<Tab[]>([]);
  const [activeId, setActiveId] = useState<string>("");
  const [views, setViews] = useState<Record<string, View>>({});
  const [input, setInput] = useState("");
  const [busy, setBusy] = useState(false);
  const [showSettings, setShowSettings] = useState(false);
  const [providers, setProviders] = useState<ProviderConfig[]>([]);
  const [keyDraft, setKeyDraft] = useState<Record<string, string>>({});
  const [hasKey, setHasKey] = useState<Record<string, boolean>>({});
  const [defaultId, setDefaultId] = useState("");
  const bottomRef = useRef<HTMLDivElement>(null);

  const activeView = views[activeId];
  const messages = activeView?.messages ?? [];

  useEffect(() => { void init(); }, []);

  async function init() {
    const list: Tab[] = await go().ListTabsForTab();
    if (list.length === 0) {
      const t: Tab = await go().CreateTabForTab("Session 1");
      setTabs([t]); setActiveId(t.id);
      setViews({ [t.id]: { tabId: t.id, messages: [], streaming: "" } });
    } else {
      setTabs(list);
      const act = list.find((t) => t.active) ?? list[list.length - 1];
      setActiveId(act.id);
      const v: Record<string, View> = {};
      for (const t of list) {
        const msgs: ChatMessage[] = await go().GetMessagesForTab(t.id);
        v[t.id] = { tabId: t.id, messages: msgs, streaming: "" };
      }
      setViews(v);
    }
    // 事件桥
    window.runtime.EventsOn("agent:text_delta", (e: StreamEvt) => {
      setViews((vs) => appendDelta(vs, e.tabId, e.text ?? ""));
    });
    window.runtime.EventsOn("agent:tool_call", (e: StreamEvt) => {
      setViews((vs) => {
        const view = vs[e.tabId]; if (!view) return vs;
        const tag = e.phase === "start" ? `🔧 ${e.name}(${e.arguments ?? ""})\n` : `✅ ${e.name} done\n`;
        return { ...vs, [e.tabId]: { ...view, streaming: view.streaming + tag } };
      });
    });
    window.runtime.EventsOn("agent:turn_done", (e: StreamEvt) => {
      setBusy(false);
      void refresh(e.tabId);
    });
    // providers
    const ps: ProviderConfig[] = await go().ListProviders();
    setProviders(ps);
    const hk: Record<string, boolean> = {};
    for (const p of ps) hk[p.id] = await go().HasProviderKeyForTab(p.id);
    setHasKey(hk);
    try { const d = await go().DefaultProviderForTab(); setDefaultId(d.id); } catch {}
  }

  function appendDelta(vs: Record<string, View>, tabId: string, text: string): Record<string, View> {
    const view = vs[tabId]; if (!view) return vs;
    return { ...vs, [tabId]: { ...view, streaming: view.streaming + text } };
  }

  async function refresh(tabId: string) {
    const msgs: ChatMessage[] = await go().GetMessagesForTab(tabId);
    setViews((vs) => ({ ...vs, [tabId]: { ...(vs[tabId] ?? { streaming: "" }), tabId, messages: msgs, streaming: "" } }));
  }

  async function submit() {
    if (!input.trim() || busy || !activeId) return;
    const text = input;
    setInput(""); setBusy(true);
    setViews((vs) => {
      const v = vs[activeId] ?? { tabId: activeId, messages: [], streaming: "" };
      return { ...vs, [activeId]: { ...v, messages: [...v.messages, { id: "local", role: "user", content: text, createdAt: new Date().toISOString() } as ChatMessage] } };
    });
    try { await go().SubmitRemoteTab(activeId, text); } catch (e) { setBusy(false); alert(String(e)); }
  }

  async function newTab() {
    const t: Tab = await go().CreateTabForTab(`Session ${tabs.length + 1}`);
    setTabs((ts) => [...ts.map((x) => ({ ...x, active: false })), t]);
    setActiveId(t.id);
    setViews((vs) => ({ ...vs, [t.id]: { tabId: t.id, messages: [], streaming: "" } }));
  }

  async function closeTab(id: string) {
    await go().CloseTabWithPolicy(id);
    const rest = tabs.filter((t) => t.id !== id);
    setTabs(rest);
    if (activeId === id && rest.length > 0) { setActiveId(rest[rest.length - 1].id); }
  }

  async function saveKey(id: string) {
    const k = keyDraft[id]; if (!k) return;
    await go().SetProviderKeyForTab(id, k);
    setKeyDraft((d) => ({ ...d, [id]: "" }));
    setHasKey((h) => ({ ...h, [id]: true }));
  }

  async function makeDefault(id: string) {
    await go().SetDefaultProviderForTab(id);
    setDefaultId(id);
  }

  useEffect(() => { bottomRef.current?.scrollIntoView({ behavior: "smooth" }); }, [messages, activeView?.streaming]);

  return (
    <div className="app">
      <aside className="sidebar">
        <div className="brand">Nex-A-Promax</div>
        <button className="btn-new" onClick={() => void newTab()}>+ New Session</button>
        <div className="tablist">
          {tabs.map((t) => (
            <div key={t.id} className={"tabitem" + (t.id === activeId ? " on" : "")} onClick={() => void go().ActivateTabForTab(t.id).then(() => setActiveId(t.id))}>
              <span className="tabtitle">{t.title}</span>
              <button className="tabclose" onClick={(e) => { e.stopPropagation(); void closeTab(t.id); }}>×</button>
            </div>
          ))}
        </div>
        <button className="btn-settings" onClick={() => setShowSettings((s) => !s)}>⚙ Settings</button>
      </aside>
      <main className="chat">
        <header className="chathead">
          {activeView ? <span>{tabs.find((t) => t.id === activeId)?.title ?? ""}</span> : <span />}
          <span className="modelbadge">{providers.find((p) => p.id === defaultId)?.model ?? "no model"}</span>
        </header>
        <div className="msgs">
          {messages.map((m, i) => (
            <div key={m.id + i} className={"msg " + m.role}>
              <div className="bubble">{m.content || (m.toolCalls?.length ? "(tool calls)" : "")}</div>
            </div>
          ))}
          {activeView?.streaming ? <div className="msg assistant"><div className="bubble streaming">{activeView.streaming}</div></div> : null}
          <div ref={bottomRef} />
        </div>
        <div className="composer">
          <textarea
            value={input}
            placeholder={busy ? "Agent is working…" : "Message the agent… (Enter to send, Shift+Enter newline)"}
            onChange={(e) => setInput(e.target.value)}
            onKeyDown={(e) => { if (e.key === "Enter" && !e.shiftKey) { e.preventDefault(); void submit(); } }}
            disabled={busy}
          />
          {busy
            ? <button className="btn-send stop" onClick={() => void go().CancelJobForTab(activeId)}>Stop</button>
            : <button className="btn-send" onClick={() => void submit()}>Send</button>}
        </div>
      </main>
      {showSettings && (
        <div className="drawer">
          <h2>Settings · BYOK</h2>
          <p className="hint">Model API keys are stored locally. Keys never leave this machine.</p>
          {providers.map((p) => (
            <div key={p.id} className="prov">
              <div className="provhead">
                <b>{p.name}</b>
                <span className="tag">{p.model}</span>
                {defaultId === p.id && <span className="tag def">default</span>}
                {hasKey[p.id] && <span className="tag ok">key set</span>}
              </div>
              <div className="provrow">
                <input
                  type="password"
                  placeholder="API Key"
                  value={keyDraft[p.id] ?? ""}
                  onChange={(e) => setKeyDraft((d) => ({ ...d, [p.id]: e.target.value }))}
                />
                <button onClick={() => void saveKey(p.id)}>Save</button>
                <button onClick={() => void makeDefault(p.id)}>Set Default</button>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
