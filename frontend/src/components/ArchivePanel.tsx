import { useEffect, useState } from "react";
import { useI18n } from "../i18n";
import { ListFoldedSessionsForTab, RestoreTabForTab } from "../../wailsjs/go/main/App";
import { store } from "../../wailsjs/go/models";

export function ArchivePanel() {
  const { t } = useI18n();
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
      <h3>{t("arch.title")}</h3>
      <p className="dim">{t("arch.hint")}</p>
      {msg && <p className="dim">{msg}</p>}
      {!items && <p className="dim">{t("arch.loading")}</p>}
      {items && items.length === 0 && <p className="dim">{t("arch.empty")}</p>}
      {items && items.map((s) => (
        <div key={s.SessionID} className="row" style={{ display: "flex", gap: 8, alignItems: "center", margin: "6px 0" }}>
          <span style={{ flex: 1 }}>{s.Title || s.SessionID}</span>
          <span className="dim">{new Date(s.UpdatedAt).toLocaleString()}</span>
          <button disabled={busy === s.SessionID} onClick={() => restore(s)}>{t("arch.restore")}</button>
        </div>
      ))}
    </div>
  );
}