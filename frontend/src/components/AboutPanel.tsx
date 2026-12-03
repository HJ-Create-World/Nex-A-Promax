import { useCallback, useEffect, useState } from "react";
import { useI18n } from "../i18n";
import { PageHeader } from "./PageHeader";
import * as App from "../../wailsjs/go/main/App";
import { ota } from "../../wailsjs/go/models";

export function AboutPanel() {
  const { t } = useI18n();
  const [checking, setChecking] = useState(false);
  const [update, setUpdate] = useState<ota.Manifest | null>(null);
  const [msg, setMsg] = useState("");
  const [version, setVersion] = useState("");

  useEffect(() => {
    try { void App.AppVersionForTab().then(setVersion).catch(() => {}); } catch { /* bindings unavailable */ }
  }, []);

  const check = useCallback(async () => {
    setChecking(true);
    setMsg("");
    try {
      const m = await App.CheckUpdateForTab();
      if (m == null) {
        setMsg("You are on the latest version.");
        setUpdate(null);
      } else {
        setUpdate(m);
      }
    } catch (e) {
      setMsg(String(e));
    } finally {
      setChecking(false);
    }
  }, []);

  async function apply() {
    if (!update) return;
    try {
      await App.ApplyUpdateForTab(update);
      setMsg("Update applied. Restart the app to use version " + update.version + ".");
    } catch (e) {
      setMsg(String(e));
    }
  }

  return (
    <div className="panel">
      <PageHeader icon="info" title={t("about.title")} desc={t("about.hint")} />
      {version ? <span className="tag modelbadge">v{version}</span> : null}
      <div className="shortcuts dim">
        <div>Ctrl+, — {t("app.settings", "Settings")}</div>
        <div>Ctrl+K — {t("search.title", "Search")}</div>
        <div>Ctrl+T — {t("app.newSession", "+ New Session")}</div>
        <div>Esc — {t("search.close", "Close search")}</div>
      </div>
      <button className="mini" disabled={checking} onClick={() => void check()}>
        {checking ? "Checking…" : "Check for updates"}
      </button>
      {update && (
        <div className="usetotal mt8">
          <span className="tag ok">{update.version}</span>
          <button className="mini" onClick={() => void apply()}>{t("about.download")}</button>
        </div>
      )}
      {update?.notes && <p className="dim">{update.notes}</p>}
      {msg && <p className="hint">{msg}</p>}
    </div>
  );
}
