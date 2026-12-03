import { useCallback, useEffect, useState } from "react";
import { useI18n } from "../i18n";
import * as App from "../../wailsjs/go/main/App";

export function WorkspaceBar() {
  const { t } = useI18n();
  const [dir, setDir] = useState("");
  const [recent, setRecent] = useState<string[]>([]);
  const [entries, setEntries] = useState<string[]>([]);
  const [open, setOpen] = useState(false);
  const [draft, setDraft] = useState("");
  const [msg, setMsg] = useState("");

  const load = useCallback(async () => {
    try {
      const d = await App.GetWorkDirForTab();
      setDir(d);
      setRecent(await App.ListRecentWorkspacesForTab());
      if (d) {
        try { setEntries(await App.ListWorkspaceDirsForTab(d)); } catch { setEntries([]); }
      }
    } catch (e) { setMsg(String(e)); }
  }, []);
  useEffect(() => { void load(); }, [load]);

  async function switchTo(d: string) {
    try {
      await App.SetWorkDirForTab(d);
      setMsg("");
      await load();
    } catch (e) { setMsg(String(e)); }
  }

  const short = dir ? dir.split(/[\\\\/]/).filter(Boolean).pop() : "";
  return (
    <div className="wsbar">
      <button className="wsbar-btn" title={dir} onClick={() => setOpen(!open)}>
        <span className="wsdir">{short || "no workspace"}</span>
      </button>
      {open && (
        <div className="wsbar-pop">
          <div className="wstree">
            <div className="dim" style={{ marginBottom: 4 }}>{dir}</div>
            {entries.map((e, i) => (
              <div key={i} className={"wsent" + (e.endsWith("/") ? " dir" : "")}>{e}</div>
            ))}
            {entries.length === 0 && <div className="dim">{t("ws.empty")}</div>}
          </div>
          <div className="wsrecent">
            {recent.filter((r) => r !== dir).map((r) => (
              <button key={r} className="mini" onClick={() => void switchTo(r)}>{r}</button>
            ))}
          </div>
          <div className="ruleform">
            <input placeholder="path…" value={draft} onChange={(e) => setDraft(e.target.value)} />
            <button onClick={() => { void switchTo(draft); setDraft(""); }}>Set</button>
          </div>
          {msg && <p className="hint">{msg}</p>}
        </div>
      )}
    </div>
  );
}