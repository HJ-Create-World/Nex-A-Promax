import { useState } from "react";
import { useI18n } from "../i18n";
import * as App from "../../wailsjs/go/main/App";

export function SpreadPanel() {
  const { t } = useI18n();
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
      <h3>{t("spread.title")}</h3>
      <p className="hint">{t("spread.hint")}</p>
      <div className="ruleform" style={{ flexDirection: "column", alignItems: "stretch", gap: 6 }}>
        <input placeholder={t("spread.keysPh")} value={keys} onChange={(e) => setKeys(e.target.value)} />
        <div style={{ display: "flex", gap: 6 }}>
          <textarea placeholder={t("spread.oldPh")} rows={5} style={{ flex: 1 }} value={oldCSV} onChange={(e) => setOld(e.target.value)} />
          <textarea placeholder={t("spread.newPh")} rows={5} style={{ flex: 1 }} value={newCSV} onChange={(e) => setNew(e.target.value)} />
        </div>
        <button onClick={() => void diff()}>{t("spread.diff")}</button>
      </div>
      {result && <pre className="reportpre">{result}</pre>}
      {msg && <p className="hint">{msg}</p>}
    </div>
  );
}
