import { useState } from "react";
import * as App from "../../wailsjs/go/main/App";

type Manifest = { version: string; url: string; sha256: string; notes: string };

type TelemetrySummary = { enabled: boolean; total: number; byName: Record<string, number>; byDay: Record<string, number> };

export function UpdatePanel() {
  const [checking, setChecking] = useState(false);
  const [manifest, setManifest] = useState<Manifest | null>(null);
  const [msg, setMsg] = useState("");
  const [applying, setApplying] = useState(false);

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
      setMsg("Update applied: " + out + " — restart to take effect.");
    } catch (e) { setMsg(String(e)); }
    setApplying(false);
  }

  return (
    <div className="panel">
      <h3>About / Update</h3>
      <p className="hint">Version 0.1.0. OTA manifest via NEXA_OTA_URL (version + SHA256 verified, atomic exe swap).</p>
      <div className="ruleform" style={{ gap: 8 }}>
        <button onClick={() => void check()} disabled={checking}>
          {checking ? "Checking…" : "Check for updates"}
        </button>
        {manifest && (
          <div className="memlist">
            <div><span className="tag">new</span> {manifest.version}</div>
            {manifest.notes && <div className="hint">{manifest.notes}</div>}
            <button onClick={() => void apply()} disabled={applying}>
              {applying ? "Downloading…" : "Download & apply"}
            </button>
          </div>
        )}
        {msg && <p className="hint">{msg}</p>}
      </div>
    </div>
  );
}


export function TelemetrySection() {
  const [s, setS] = useState<TelemetrySummary | null>(null);
  const [busy, setBusy] = useState(false);

  async function load() {
    setBusy(true);
    try { setS((await App.TelemetryStatusForTab()) as TelemetrySummary); } catch (e) { console.error(e); }
    setBusy(false);
  }
  if (s === null && !busy) load(); // 首次挂载拉取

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

  if (!s) return null;
  return (
    <div className="section">
      <h3>Local telemetry</h3>
      <p className="dim">Counts stay on this machine. Nothing is uploaded.</p>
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
          <button onClick={reset} disabled={busy}>Reset counters</button>
        </div>
      )}
    </div>
  );
}
