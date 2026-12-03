import { useState } from "react";
import { useI18n } from "../i18n";
import { PageHeader } from "./PageHeader";
import * as App from "../../wailsjs/go/main/App";

export function SpreadPanel() {
  const { t } = useI18n();
  const [oldCSV, setOld] = useState("");
  const [newCSV, setNew] = useState("");
  const [keys, setKeys] = useState("");
  const [result, setResult] = useState("");
  const [msg, setMsg] = useState("");
  const [fileRef, setFileRef] = useState<HTMLInputElement | null>(null);

  async function importXlsx(target: "old" | "new") {
    if (!fileRef) return;
    fileRef.value = "";
    fileRef.click();
    fileRef.onchange = async () => {
      const f = fileRef.files?.[0];
      if (!f) return;
      try {
        // Wails 绑定收 Go 侧路径：前端读不到绝对路径，用 File ArrayBuffer 落临时路径不可行——
        // 这里走 HTML5 读取文本仅支持 csv；xlsx 用 Go 侧路径（Wails fileRef 给绝对路径）
        const csv = await (App.SpreadXlsxReadForTab as unknown as (p: string) => Promise<string>)((f as unknown as { path?: string }).path || f.name);
        if (target === "old") setOld(csv); else setNew(csv);
        setMsg("");
      } catch (e) { setMsg(String(e)); }
    };
  }

  async function exportXlsx(side: "old" | "new") {
    const csv = side === "old" ? oldCSV : newCSV;
    if (!csv.trim()) { setMsg("nothing to export"); return; }
    const p = side === "old" ? "old-export.xlsx" : "new-export.xlsx";
    try {
      await (App.SpreadXlsxWriteForTab as unknown as (c: string, p: string) => Promise<void>)(csv, p);
      setMsg("written: " + p);
    } catch (e) { setMsg(String(e)); }
  }

  async function diff() {
    if (!oldCSV.trim() || !newCSV.trim()) { setMsg("both versions are required"); return; }
    try {
      setResult(await App.SpreadDiffForTab(oldCSV, newCSV, keys));
      setMsg("");
    } catch (e) { setMsg(String(e)); }
  }

  return (
    <div className="panel">
      <PageHeader icon="📊" title={t("spread.title")} desc={t("spread.hint")} />
      <div className="ruleform" style={{ flexDirection: "column", alignItems: "stretch", gap: 6 }}>
        <input placeholder={t("spread.keysPh")} value={keys} onChange={(e) => setKeys(e.target.value)} />
        <div style={{ display: "flex", gap: 6 }}>
          <textarea placeholder={t("spread.oldPh")} rows={5} style={{ flex: 1 }} value={oldCSV} onChange={(e) => setOld(e.target.value)} />
          <textarea placeholder={t("spread.newPh")} rows={5} style={{ flex: 1 }} value={newCSV} onChange={(e) => setNew(e.target.value)} />
        </div>
        <div style={{ display: "flex", gap: 6, flexWrap: "wrap" }}>
          <button onClick={() => void diff()}>{t("spread.diff")}</button>
          <button className="mini" onClick={() => void importXlsx("old")}>⬆ xlsx → old</button>
          <button className="mini" onClick={() => void importXlsx("new")}>⬆ xlsx → new</button>
          <button className="mini" onClick={() => void exportXlsx("old")}>⬇ old → xlsx</button>
          <button className="mini" onClick={() => void exportXlsx("new")}>⬇ new → xlsx</button>
          <input ref={setFileRef} type="file" accept=".xlsx" style={{ display: "none" }} />
        </div>
      </div>
      {result && <pre className="reportpre">{result}</pre>}
      {msg && <p className="hint">{msg}</p>}
    </div>
  );
}
