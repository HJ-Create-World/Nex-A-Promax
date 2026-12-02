import { useCallback, useState } from "react";
import * as App from "../../wailsjs/go/main/App";
import { ota } from "../../wailsjs/go/models";

export function AboutPanel() {
  const [checking, setChecking] = useState(false);
  const [update, setUpdate] = useState<ota.Manifest | null>(null);
  const [msg, setMsg] = useState("");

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
      <h3>About & Update</h3>
      <p className="hint">Nex-A-Promax — local-first AI agent workbench. OTA needs NEXA_OTA_URL.</p>
      <button className="mini" disabled={checking} onClick={() => void check()}>
        {checking ? "Checking…" : "Check for updates"}
      </button>
      {update && (
        <div className="usetotal" style={{ marginTop: 8 }}>
          <span className="tag ok">{update.version}</span>
          <button className="mini" onClick={() => void apply()}>Download & install</button>
        </div>
      )}
      {update?.notes && <p className="dim">{update.notes}</p>}
      {msg && <p className="hint">{msg}</p>}
    </div>
  );
}
