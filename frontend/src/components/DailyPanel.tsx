import { useCallback, useEffect, useState } from "react";
import { useI18n } from "../i18n";
import { PageHeader } from "./PageHeader";
import * as App from "../../wailsjs/go/main/App";
import { daily } from "../../wailsjs/go/models";

export function DailyPanel() {
  const { t } = useI18n();
  const [reports, setReports] = useState<daily.Report[]>([]);
  const [current, setCurrent] = useState<daily.Report | null>(null);
  const [msg, setMsg] = useState("");
  const [sources, setSources] = useState<daily.CustomSource[]>([]);
  const [srcName, setSrcName] = useState("");
  const [srcUrl, setSrcUrl] = useState("");
  const [tpl, setTpl] = useState("");
  const [tplLoaded, setTplLoaded] = useState(false);

  const loadSources = useCallback(async () => {
    try { setSources(await App.ListDailySourcesForTab()); }
    catch (e) { setMsg(String(e)); }
  }, []);

  const load = useCallback(async () => {
    try { setReports(await App.DailyReportsForTab(30)); }
    catch (e) { setMsg(String(e)); }
  }, []);
  const loadTpl = useCallback(async () => {
    try {
      const t = await (App.DailyTemplateGetForTab as unknown as () => Promise<unknown>)();
      setTpl(t ? JSON.stringify(t, null, 2) : "");
      setTplLoaded(true);
    } catch (e) { setMsg(String(e)); }
  }, []);
  useEffect(() => { void load(); void loadSources(); void loadTpl(); }, [load, loadSources, loadTpl]);

  async function addSource() {
    if (!srcName.trim() || !srcUrl.trim()) { setMsg(t("daily.needNameUrl")); return; }
    try {
      await App.AddDailySourceForTab(srcName.trim(), srcUrl.trim());
      setMsg(t("daily.sourceAdded") + srcName.trim());
      setSrcName(""); setSrcUrl("");
      await loadSources();
    } catch (e) { setMsg(String(e)); }
  }

  async function removeSource(n: string) {
    try {
      await App.RemoveDailySourceForTab(n);
      setMsg(t("daily.sourceRemoved") + n);
      await loadSources();
    } catch (e) { setMsg(String(e)); }
  }

  async function view(day: string) {
    try { setCurrent(await App.DailyReportForTab(day)); }
    catch (e) { setMsg(String(e)); }
  }

  async function exportDay(day: string) {
    try {
      const p = await (App.ExportReportForTab as unknown as (d: string) => Promise<string>)(day);
      setMsg(t("daily.exported") + p);
    } catch (e) { setMsg(String(e)); }
  }

  async function generate() {
    try {
      await App.DailyGenerateForTab();
      setMsg(t("daily.generated"));
      await load();
    } catch (e) { setMsg(String(e)); }
  }

  async function saveTpl() {
    if (!tpl.trim()) { await resetTpl(); return; }
    try {
      const obj = JSON.parse(tpl);
      await (App.DailyTemplateSaveForTab as unknown as (x: unknown) => Promise<void>)(obj);
      setMsg(t("daily.tplSaved"));
    } catch (e) {
      setMsg(t("daily.tplBadJson") + ": " + String(e));
    }
  }
  async function resetTpl() {
    try {
      await (App.DailyTemplateSaveForTab as unknown as (x: unknown) => Promise<void>)({});
      setMsg(t("daily.tplReset2"));
      await loadTpl();
    } catch (e) { setMsg(String(e)); }
  }

  return (
    <div className="panel">
      <PageHeader icon="news" title={t("daily.title")} desc={t("daily.hint")} />
      <div className="revbox" style={{ marginTop: 8 }}>
        <h4>{t("daily.tplTitle")}</h4>
        <p className="hint">{t("daily.tplHint")}</p>
        <textarea
          rows={6}
          placeholder='{"header": "# 我的一天 {{date}}", "itemFormat": "* {{title}} <{{url}}>"}'
          value={tplLoaded ? tpl : ""}
          onChange={(e) => setTpl(e.target.value)}
          style={{ width: "100%" }}
        />
        <button style={{ marginTop: 4 }} onClick={() => void saveTpl()}>{t("daily.tplSave")}</button>
        <button className="mini" style={{ marginLeft: 8 }} onClick={() => void resetTpl()}>{t("daily.tplReset")}</button>
      </div>
      <button onClick={() => void generate()}>{t("daily.generate")}</button>
      <div className="revbox" style={{ marginTop: 8 }}>
        <h4>Custom RSS sources ({sources.length})</h4>
        <ul className="memlist">
          {sources.map((s) => (
            <li key={s.name}>
              <span className="tag">{s.name}</span> {s.url}
              <button className="mini" onClick={() => void removeSource(s.name)}>{t("daily.remove")}</button>
            </li>
          ))}
          {sources.length === 0 && <li className="dim">{t("daily.noSources")}</li>}
        </ul>
        <div className="ruleform">
          <input placeholder={t("daily.namePh")} style={{ maxWidth: 110 }} value={srcName} onChange={(e) => setSrcName(e.target.value)} />
          <input placeholder={t("daily.urlPh")} value={srcUrl} onChange={(e) => setSrcUrl(e.target.value)} />
          <button onClick={() => void addSource()}>{t("daily.add")}</button>
        </div>
      </div>
      <ul className="memlist" style={{ marginTop: 8 }}>
        {reports.map((r) => (
          <li key={r.day}>
            <span className="tag">{r.itemCount} items</span>
            <strong>{r.day}</strong>
            <span className="dim"> {r.sources}</span>
            <button className="mini" onClick={() => void view(r.day)}>{t("daily.view")}</button>
            <button className="mini" onClick={() => void exportDay(r.day)}>{t("daily.export")}</button>
          </li>
        ))}
        {reports.length === 0 && <li className="dim">{t("daily.noReports")}</li>}
      </ul>
      {current && (
        <pre className="reportpre">{current.content}</pre>
      )}
      {msg && <p className="hint">{msg}</p>}
    </div>
  );
}
