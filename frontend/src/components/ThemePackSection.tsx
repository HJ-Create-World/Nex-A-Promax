import { useState } from "react";
import { useI18n } from "../i18n";
import { exportThemePack, applyThemePack, clearThemePack } from "../theme";
import type { ThemePack } from "../theme";

const LS_KEY = "nexa.themepack";

// F6.2 主题包：导出当前 CSS 变量集 / 导入注入 / 恢复默认
export function ThemePackSection() {
  const { t } = useI18n();
  const [draft, setDraft] = useState("");
  const [msg, setMsg] = useState("");

  function doExport() {
    const pack = exportThemePack("custom");
    const json = JSON.stringify(pack, null, 2);
    setDraft(json);
    try { navigator.clipboard?.writeText(json); setMsg(t("tp.copied", "copied to clipboard + box below")); }
    catch { setMsg(t("tp.copiedBox", "in box below")); }
  }

  function doImport() {
    try {
      const pack = JSON.parse(draft) as ThemePack;
      if (!pack || typeof pack.vars !== "object") throw new Error("bad pack");
      applyThemePack(pack);
      localStorage.setItem(LS_KEY, JSON.stringify(pack));
      setMsg(t("tp.applied", "theme pack applied"));
    } catch (e) { setMsg(t("tp.bad", "invalid theme pack") + ": " + String(e).slice(0, 80)); }
  }

  function doReset() {
    clearThemePack();
    localStorage.removeItem(LS_KEY);
    setMsg(t("tp.reset", "back to default tokens"));
  }

  return (
    <div className="tpsec">
      <div className="flexrow">
        <button className="mini" onClick={doExport}>{t("tp.export", "Export current")}</button>
        <button className="mini" onClick={doImport}>{t("tp.import", "Apply pasted")}</button>
        <button className="mini" onClick={doReset}>{t("tp.resetBtn", "Reset")}</button>
      </div>
      <textarea rows={5} className="wfull" placeholder={t("tp.ph", "paste theme pack JSON here")}
        value={draft} onChange={(e) => setDraft(e.target.value)} />
      {msg && <p className="hint">{msg}</p>}
    </div>
  );
}
