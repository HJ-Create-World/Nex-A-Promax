import { useCallback, useEffect, useRef, useState } from "react";
import "./App.css";
import * as App from "../wailsjs/go/main/App";
import { EventsOn } from "../wailsjs/runtime/runtime";
import { agent, provider } from "../wailsjs/go/models";

type View = { messages: agent.Message[]; streaming: string };

export default function AppRoot() {
  const [tabs, setTabs] = useState<agent.Tab[]>([]);
  const [activeId, setActiveId] = useState("");
  const [views, setViews] = useState<Record<string, View>>({});
  const [input, setInput] = useState("");
  const [busy, setBusy] = useState(false);
  const [showSettings, setShowSettings] = useState(false);
  const [providers, setProviders] = useState<provider.ProviderConfig[]>([]);
  const [keyDraft, setKeyDraft] = useState<Record<string, string>>({});
  const [hasKey, setHasKey] = useState<Record<string, boolean>>({});
  const [defaultId, setDefaultId] = useState("");
  const [err, setErr] = useState("");
  const bottomRef = useRef<HTMLDivElement>(null);

  const activeView = views[activeId];
  const messages = activeView?.messages ?? [];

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
            ? `🔧 ${e.name} ${e.arguments ?? ""}\n`
            : `↳ done\n`;
          return { ...vs, [e.tabId]: { ...view, streaming: view.streaming + tag } };
        });
      });
      EventsOn("agent:turn_done", (e: any) => {
        setBusy(false);
        void refresh(e.tabId);
      });
      EventsOn("agent:error", (e: any) => {
        setBusy(false);
        setErr(e.error_text ?? "unknown error");
      });

      const ps = await App.ListProviders();
      setProviders(ps);
      const hk: Record<string, boolean> = {};
      for (const p of ps) hk[p.id] = await App.HasProviderKeyForTab(p.id);
      setHasKey(hk);
      const d = await App.DefaultProviderForTab();
      setDefaultId(d.id);
    } catch (e) { setErr(String(e)); }
  }, [refresh]);

  useEffect(() => { void init(); }, [init]);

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

  async function saveKey(id: string) {
    const k = keyDraft[id]; if (!k) return;
    await App.SetProviderKeyForTab(id, k);
    setKeyDraft((d) => ({ ...d, [id]: "" }));
    setHasKey((h) => ({ ...h, [id]: true }));
  }

  async function makeDefault(id: string) {
    await App.SetDefaultProviderForTab(id);
    setDefaultId(id);
  }

  useEffect(() => { bottomRef.current?.scrollIntoView({ behavior: "smooth" }); }, [messages.length, activeView?.streaming]);

  return (
    <div className="app">
      <aside className="sidebar">
        <div className="brand">Nex-A-Promax</div>
        <button className="btn-new" onClick={() => void newTab()}>+ New Session</button>
        <div className="tablist">
          {tabs.map((t) => (
            <div key={t.id} className={"tabitem" + (t.id === activeId ? " on" : "")}
              onClick={() => { void App.ActivateTabForTab(t.id).then(() => setActiveId(t.id)); }}>
              <span className="tabtitle">{t.title}</span>
              <button className="tabclose" onClick={(e) => { e.stopPropagation(); void closeTab(t.id); }}>×</button>
            </div>
          ))}
        </div>
        <button className="settings-btn" onClick={() => setShowSettings((s) => !s)}>⚙ Settings</button>
      </aside>
      <main className="chat">
        <header className="chathead">
          <span>{tabs.find((t) => t.id === activeId)?.title ?? ""}</span>
          <span className="modelbadge">
            {(() => { const p = providers.find((p) => p.id === defaultId); return p ? p.model : "no model"; })()}
          </span>
        </header>
        <div className="msgs">
          {messages.length === 0 && !activeView?.streaming && (
            <div className="empty">
              <h3>Start a conversation</h3>
              <p>Messages go through your configured provider (BYOK).</p>
              <p className="dim">Set your API key in ⚙ Settings first.</p>
            </div>
          )}
          {messages.map((m, i) => (
            <div key={m.id + "-" + i} className={"msg " + m.role}>
              <div className="bubble">
                {m.content || (m.toolCalls && m.toolCalls.length ? "(tool use)" : "")}
              </div>
            </div>
          ))}
          {activeView?.streaming ? (
            <div className="msg assistant"><div className="bubble streaming">{activeView.streaming}</div></div>
          ) : null}
          <div ref={bottomRef} />
        </div>
        {err && <div className="errbar">⚠ {err}</div>}
        <div className="composer">
          <textarea
            value={input}
            placeholder={busy ? "Agent is working…" : "Message the agent… (Enter to send, Shift+Enter for newline)"}
            onChange={(e) => setInput(e.target.value)}
            onKeyDown={(e) => { if (e.key === "Enter" && !e.shiftKey) { e.preventDefault(); void submit(); } }}
            disabled={busy}
          />
          {busy
            ? <button className="btn-send stop" onClick={() => void App.CancelJobForTab(activeId)}>Stop</button>
            : <button className="btn-send" onClick={() => void submit()} disabled={!input.trim()}>Send</button>}
        </div>
      </main>
      {showSettings && (
        <div className="drawer">
          <div className="drawerhead">
            <h2>Settings · BYOK</h2>
            <button className="tabclose" onClick={() => setShowSettings(false)}>×</button>
          </div>
          <p className="hint">Model API keys are stored locally on this machine only.</p>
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
