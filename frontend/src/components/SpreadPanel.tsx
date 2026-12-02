import { useState } from "react";
import * as App from "../../wailsjs/go/main/App";

export function SpreadPanel() {
  const [oldCSV, setOld] = useState("");
  const [newCSV, setNew] = useState("");
  const [keys, setKeys] = useState("");
  const [result, setResult] = useState("");
  const [msg, setMsg] = useState("");

  async function diff() {
    if (!oldCSV.trim() || !newCSV.trim()) { setMsg("both versions are required"); return; }
    try {
      setResult(await App.SpreadDiffForTab(oldCSV, newCSV, keys));
      setMsg("");
    } catch (e) { setMsg(String(e)); }
  }

  return (
    <div className="panel">
      <h3>BOM / Spreadsheet Diff</h3>
      <p className="hint">Paste two CSV versions. Optional key columns (comma separated, e.g. PartNo) align rows.</p>
      <div className="ruleform" style={{ flexDirection: "column", alignItems: "stretch", gap: 6 }}>
        <input placeholder="key headers (optional)" value={keys} onChange={(e) => setKeys(e.target.value)} />
        <div style={{ display: "flex", gap: 6 }}>
          <textarea placeholder="old version CSV…" rows={5} style={{ flex: 1 }} value={oldCSV} onChange={(e) => setOld(e.target.value)} />
          <textarea placeholder="new version CSV…" rows={5} style={{ flex: 1 }} value={newCSV} onChange={(e) => setNew(e.target.value)} />
        </div>
        <button onClick={() => void diff()}>Diff</button>
      </div>
      {result && <pre className="reportpre">{result}</pre>}
      {msg && <p className="hint">{msg}</p>}
    </div>
  );
}
