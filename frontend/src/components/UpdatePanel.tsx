import { useEffect, useState } from "react";
import { useI18n } from "../i18n";
import { PageHeader } from "./PageHeader";
import * as App from "../../wailsjs/go/main/App";

type Manifest = { version: string; url: string; sha256: string; notes: string };

type TelemetrySummary = { enabled: boolean; total: number; byName: Record<string, number>; byDay: Record<string, number>; exportNote?: string };

export function UpdatePanel() {
  const { t } = useI18n();
  const [checking, setChecking] = useState(false);
  const [manifest, setManifest] = useState<Manifest | null>(null);
  const [msg, setMsg] = useState("");
  const [applying, setApplying] = useState(false);
  const [applied, setApplied] = useState(false);

  async function check() {
    setChecking(true);
    setMsg("");
    setManifest(null);
    try {
      const m = (await App.CheckUpdateForTab()) as Manifest | null;
      if (m) setManifest(m);
      else setMsg("You are up to date.");
    } catch (e) { setMsg(String(e)); }
    setChecking(false);
  }

  async function apply() {
    if (!manifest) return;
    setApplying(true);
    try {
      const out = await App.ApplyUpdateForTab(manifest);
      setApplied(true);
      setMsg("Update applied: " + out + " — restart to take effect.");
    } catch (e) { setMsg(String(e)); }
    setApplying(false);
  }

  return (
    <div className="panel">
      <PageHeader icon="download" title={t("upd.title")} desc={t("upd.hint")} />
      <div className="ruleform gap8">
        <button onClick={() => void check()} disabled={checking}>
          {checking ? "Checking…" : "Check for updates"}
        </button>
        {manifest && (
          <div className="memlist">
            <div><span className="tag">{t("upd.new")}</span> {manifest.version}</div>
            {manifest.notes && <div className="hint">{manifest.notes}</div>}
            <button className="mini" onClick={() => void apply()} disabled={applying}>
              {applying ? "Downloading…" : "Download & apply"}
            </button>
          </div>
        )}
        {applied && (
          <button className="mini" onClick={() => void App.RestartForTab()}>
            {t("upd.restart", "Restart now")}
          </button>
        )}
        {msg && <p className="hint">{msg}</p>}
      </div>
    </div>
  );
}


export function TelemetrySection() {
  const { t } = useI18n();
  const [s, setS] = useState<TelemetrySummary | null>(null);
  const [busy, setBusy] = useState(false);

  async function load() {
    setBusy(true);
    try { setS((await App.TelemetryStatusForTab()) as TelemetrySummary); } catch (e) { console.error(e); }
    setBusy(false);
  }
  useEffect(() => {
    // 渲染期不得调用绑定：同步抛错会炸掉整树（About tab 空白根因）
    try { void load(); } catch { /* bindings unavailable */ }
  }, []);

  async function toggle() {
    if (!s) return;
    setBusy(true);
    try { await App.TelemetrySetEnabledForTab(!s.enabled); } catch (e) { console.error(e); }
    await load();
  }
  async function reset() {
    setBusy(true);
    try { await App.TelemetryResetForTab(); } catch (e) { console.error(e); }
    await load();
  }
  async function exportCsv() {
    setBusy(true);
    try {
      const r = (await (App as unknown as { TelemetryExportForTab: () => Promise<[string, number]> }).TelemetryExportForTab());
      const [path, rows] = r;
      setS((prev) => prev ? { ...prev, exportNote: path + " (" + rows + " rows)" } : prev);
    } catch (e) { console.error(e); }
    setBusy(false);
  }

  if (!s) return null;
  return (
    <div className="section">
      <h3>{t("upd.teleTitle")}</h3>
      <p className="dim">{t("upd.teleHint")}</p>
      {s.exportNote && <p className="dim">exported: {s.exportNote}</p>}
      <label>
        <input type="checkbox" checked={s.enabled} onChange={toggle} disabled={busy} />
        {" "}Enable local usage counters
      </label>
      {s.enabled && (
        <div>
          <p>Events: {s.total}</p>
          <ul>
            {Object.entries(s.byName).map(([k, v]) => (
              <li key={k}>{k}: {v}</li>
            ))}
          </ul>
          <button className="mini" onClick={() => void exportCsv()} disabled={busy}>{t("tele.exportCsv", "Export CSV")}</button>
          <button className="mini" onClick={() => void reset()} disabled={busy}>{t("upd.reset")}</button>
        </div>
      )}
    </div>
  );
}
