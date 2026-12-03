import { useState } from "react";
import { useI18n } from "../i18n";
import { PageHeader } from "./PageHeader";
import * as App from "../../wailsjs/go/main/App";

export function TranslatePanel() {
  const { t } = useI18n();
  const [text, setText] = useState("");
  const [lang, setLang] = useState("中文");
  const [providers, setProviders] = useState("");
  const [glossary, setGlossary] = useState("");
  const [out, setOut] = useState("");
  const [msg, setMsg] = useState("");

  async function run(parallel: boolean) {
    if (!text.trim()) { setMsg(t("tr.needText")); return; }
    let g: Record<string, string> = {};
    if (glossary.trim()) {
      try { g = JSON.parse(glossary); } catch { setMsg(t("tr.badGlossary")); return; }
    }
    try {
      if (parallel) {
        const ids = providers.split(",").map((s) => s.trim()).filter(Boolean);
        const r = await (App.ParallelTranslateForTab as unknown as (a: string, b: string, c: string[], d: Record<string, string>) => Promise<string>)(text, lang, ids, g);
        setOut(r);
      } else {
        const r = await (App.TranslateTextForTab as unknown as (a: string, b: string) => Promise<string>)(text, lang);
        setOut(r);
      }
      setMsg("");
    } catch (e) { setMsg(String(e)); }
  }

  return (
    <div className="panel">
      <PageHeader icon="🌐" title={t("tr.title")} desc={t("tr.hint")} />
      <textarea rows={4} placeholder={t("tr.textPh")} value={text} onChange={(e) => setText(e.target.value)} style={{ width: "100%" }} />
      <div className="ruleform" style={{ marginTop: 6 }}>
        <input placeholder={t("tr.langPh")} style={{ maxWidth: 110 }} value={lang} onChange={(e) => setLang(e.target.value)} />
        <input placeholder={t("tr.provPh")} value={providers} onChange={(e) => setProviders(e.target.value)} />
      </div>
      <textarea rows={2} placeholder={t("tr.glossPh")} value={glossary} onChange={(e) => setGlossary(e.target.value)} style={{ width: "100%", marginTop: 6 }} />
      <div style={{ marginTop: 6 }}>
        <button onClick={() => void run(false)}>{t("tr.translate")}</button>
        <button style={{ marginLeft: 8 }} onClick={() => void run(true)}>{t("tr.parallel")}</button>
      </div>
      {out && <pre className="reportpre">{out}</pre>}
      {msg && <p className="hint">{msg}</p>}
    </div>
  );
}