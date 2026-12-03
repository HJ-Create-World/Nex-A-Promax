import { useEffect, useState } from "react";
import { useI18n } from "../i18n";
import { PageHeader } from "./PageHeader";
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
      <PageHeader icon="archive" title={t("arch.title")} desc={t("arch.hint")} />
      {msg && <p className="dim">{msg}</p>}
      {!items && <p className="dim">{t("arch.loading")}</p>}
      {items && items.length === 0 && <p className="dim">{t("arch.empty")}</p>}
      {items && items.map((s) => (
        <div key={s.SessionID} className="row archrow">
          <span className="flex1">{s.Title || s.SessionID}</span>
          <span className="dim">{new Date(s.UpdatedAt).toLocaleString()}</span>
          <button className="mini" disabled={busy === s.SessionID} onClick={() => restore(s)}>{t("arch.restore")}</button>
        </div>
      ))}
    </div>
  );
}