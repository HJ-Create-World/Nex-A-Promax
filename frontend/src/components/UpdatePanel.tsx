import { useState } from "react";
import * as App from "../../wailsjs/go/main/App";

type Manifest = { version: string; url: string; sha256: string; notes: string };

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
