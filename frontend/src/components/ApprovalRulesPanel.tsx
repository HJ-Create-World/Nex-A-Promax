import { useCallback, useEffect, useState } from "react";
import * as App from "../../wailsjs/go/main/App";

// wire 真实形状：Rule.Scope 是接口，序列化为 {kind,id}；生成的 TS 类不可靠，本地声明
export interface WireScope { kind: string; id: string }
export interface WireRule {
  name: string;
  hookPoint: string;
  scope: WireScope | string; // 兼容两种序列化
  match: string;
  inputContains: string;
  verdict: string;
  replacement: string;
  reason: string;
  disabled: boolean;
}

function scopeKind(s: WireScope | string | undefined): string {
  if (!s) return "";
  if (typeof s === "string") return s;
  return s.kind;
}

export function ApprovalRulesPanel() {
  const [rules, setRules] = useState<WireRule[]>([]);
  const [draft, setDraft] = useState({
    name: "", hookPoint: "tool.before", scopeKind: "tool", match: "", inputContains: "", verdict: "deny", reason: "",
  });
  const [msg, setMsg] = useState("");

  const load = useCallback(async () => {
    try { setRules((await App.ListApprovalRulesForTab()) as unknown as WireRule[]); } catch (e) { setMsg(String(e)); }
  }, []);
  useEffect(() => { void load(); }, [load]);

  async function add() {
    if (!draft.name || !draft.match) { setMsg("name and match are required"); return; }
    const next: WireRule[] = [
      ...rules,
      {
        name: draft.name, hookPoint: draft.hookPoint, scope: { kind: draft.scopeKind, id: "" },
        match: draft.match, inputContains: draft.inputContains,
        verdict: draft.verdict, replacement: "", reason: draft.reason, disabled: false,
      },
    ];
    try {
      await (App.SaveApprovalRulesForTab as (r: unknown) => Promise<void>)(next);
      setMsg("saved");
      setDraft((d) => ({ ...d, name: "", match: "", inputContains: "", reason: "" }));
      await load();
    } catch (e) { setMsg(String(e)); }
  }

  async function toggle(r: WireRule) {
    const next = rules.map((x) => (x.name === r.name ? { ...x, disabled: !x.disabled } : x));
    try { await App.SaveApprovalRulesForTab(next as never); await load(); } catch (e) { setMsg(String(e)); }
  }

  async function remove(r: WireRule) {
    try { await (App.SaveApprovalRulesForTab as (r: unknown) => Promise<void>)(rules.filter((x) => x.name !== r.name)); await load(); } catch (e) { setMsg(String(e)); }
  }

  return (
    <div className="panel">
      <h3>Approval Rules (hooks.json)</h3>
      <p className="hint">Match tool calls and decide: allow / deny / replace / require approval. Rules run in order, first non-continue wins.</p>
      <table className="ruletable">
        <thead><tr><th>Name</th><th>Hook</th><th>Scope</th><th>Match</th><th>Contains</th><th>Verdict</th><th></th></tr></thead>
        <tbody>
          {rules.map((r) => (
            <tr key={r.name} className={r.disabled ? "off" : ""}>
              <td>{r.name}</td><td>{r.hookPoint}</td><td>{scopeKind(r.scope)}</td>
              <td><code>{r.match}</code></td><td><code>{r.inputContains || "-"}</code></td>
              <td><span className={"tag " + r.verdict}>{r.verdict}</span></td>
              <td>
                <button onClick={() => void toggle(r)}>{r.disabled ? "enable" : "disable"}</button>
                <button onClick={() => void remove(r)}>del</button>
              </td>
            </tr>
          ))}
          {rules.length === 0 && <tr><td colSpan={7} className="dim">No rules yet — everything is allowed.</td></tr>}
        </tbody>
      </table>
      <div className="ruleform">
        <input placeholder="name" value={draft.name} onChange={(e) => setDraft((d) => ({ ...d, name: e.target.value }))} />
        <select value={draft.hookPoint} onChange={(e) => setDraft((d) => ({ ...d, hookPoint: e.target.value }))}>
          {["tool.before", "tool.after", "session.append", "provider.request"].map((h) => <option key={h}>{h}</option>)}
        </select>
        <select value={draft.scopeKind} onChange={(e) => setDraft((d) => ({ ...d, scopeKind: e.target.value }))}>
          {["global", "project", "provider", "mcp_server", "tool"].map((s) => <option key={s}>{s}</option>)}
        </select>
        <input placeholder="tool match (e.g. run_command)" value={draft.match} onChange={(e) => setDraft((d) => ({ ...d, match: e.target.value }))} />
        <input placeholder="input contains (e.g. danger)" value={draft.inputContains} onChange={(e) => setDraft((d) => ({ ...d, inputContains: e.target.value }))} />
        <select value={draft.verdict} onChange={(e) => setDraft((d) => ({ ...d, verdict: e.target.value }))}>
          {["allow", "deny", "replace", "approve"].map((v) => <option key={v}>{v}</option>)}
        </select>
        <input placeholder="reason" value={draft.reason} onChange={(e) => setDraft((d) => ({ ...d, reason: e.target.value }))} />
        <button onClick={() => void add()}>Add Rule</button>
      </div>
      {msg && <p className="hint">{msg}</p>}
    </div>
  );
}
