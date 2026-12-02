import { useEffect, useState } from "react";
import { ListFoldedSessionsForTab, RestoreTabForTab } from "../../wailsjs/go/main/App";
import { store } from "../../wailsjs/go/models";

export function ArchivePanel() {
  const [items, setItems] = useState<store.CatalogSession[] | null>(null);
  const [busy, setBusy] = useState("");
  const [msg, setMsg] = useState("");

  const refresh = async () => {
    try { setItems(await ListFoldedSessionsForTab()); } catch (e) { setMsg(String(e)); }
  };
  useEffect(() => { refresh(); }, []);

  const restore = async (s: store.CatalogSession) => {
    setBusy(s.SessionID);
    setMsg("");
    try {
      await RestoreTabForTab(s.SessionID, s.Title);
      setMsg("restored: " + s.Title);
      await refresh();
    } catch (e) { setMsg(String(e)); }
    setBusy("");
  };

  return (
    <div className="panel">
      <h3>Folded topics</h3>
      <p className="dim">Closed tabs are archived here. Restore reopens the tab with full history.</p>
      {msg && <p className="dim">{msg}</p>}
      {!items && <p className="dim">Loading…</p>}
      {items && items.length === 0 && <p className="dim">Nothing archived yet.</p>}
      {items && items.map((s) => (
        <div key={s.SessionID} className="row" style={{ display: "flex", gap: 8, alignItems: "center", margin: "6px 0" }}>
          <span style={{ flex: 1 }}>{s.Title || s.SessionID}</span>
          <span className="dim">{new Date(s.UpdatedAt).toLocaleString()}</span>
          <button disabled={busy === s.SessionID} onClick={() => restore(s)}>Restore</button>
        </div>
      ))}
    </div>
  );
}