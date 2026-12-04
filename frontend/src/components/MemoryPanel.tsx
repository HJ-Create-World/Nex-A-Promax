import { useCallback, useEffect, useState } from "react";
import { useI18n } from "../i18n";
import * as App from "../../wailsjs/go/main/App";
import { memory } from "../../wailsjs/go/models";

export function MemoryPanel() {
  const { t } = useI18n();
  const [layer, setLayer] = useState("project");
  const [hits, setHits] = useState<memory.Hit[]>([]);
  const [section, setSection] = useState("");
  const [text, setText] = useState("");
  const [msg, setMsg] = useState("");
  const [importPath, setImportPath] = useState("");
  const [revs, setRevs] = useState<memory.Revision[]>([]);
  const [kw, setKw] = useState("");
  const [recall, setRecall] = useState<memory.Hit[] | null>(null);

  const loadRevs = useCallback(async () => {
    try { setRevs(await App.ListMemoryRevisionsForTab("pending")); }
    catch (e) { setMsg(String(e)); }
  }, []);

  const load = useCallback(async (l: string) => {
    try { setHits(await App.ListMemoryForTab(l)); } catch (e) { setMsg(String(e)); }
  }, []);
  useEffect(() => { void load(layer); void loadRevs(); }, [layer, load, loadRevs]);

  async function resolve(id: string, approve: boolean) {
    try {
      await App.ResolveMemoryRevisionForTab(id, approve);
      setMsg(approve ? t("mem.approved") + id : t("mem.rejected") + id);
      await loadRevs();
      await load(layer);
    } catch (e) { setMsg(String(e)); }
  }

  async function add() {
    if (!text.trim()) return;
    try {
      await App.AddMemoryForTab(layer, section.trim() || "general", text.trim());
      setText(""); setMsg(t("mem.saved"));
      await load(layer);
    } catch (e) { setMsg(String(e)); }
  }

  async function runRecall() {
    const words = kw.split(/[ ,]+/).filter(Boolean);
    if (words.length === 0) { setRecall([]); return; }
    try { setRecall(await App.RecallMemoryForTab(words, 10)); }
    catch (e) { setMsg(String(e)); }
  }

  async function del(h: memory.Hit) {
    try {
      await App.DeleteMemoryForTab(h.layer, h.text);
      await load(layer);
    } catch (e) { setMsg(String(e)); }
  }

  async function exportAll() {
    try {
      const res = await App.MemoryExportForTab();
      const n = res?.count ?? 0;
      const path = res?.path ?? "";
      setMsg(t("mem.exported").replace("{n}", String(n)) + " — " + path);
    } catch (e) { setMsg(String(e)); }
  }

  async function importAll() {
    const p = importPath.trim();
    if (!p) return;
    try {
      const n = await App.MemoryImportForTab(p, true);
      setMsg(t("mem.imported").replace("{n}", String(n)));
      await load(layer);
    } catch (e) { setMsg(String(e)); }
  }

  return (
    <div className="panel">
      <h3>{t("mem.title")}</h3>
      <p className="hint">{t("mem.hint")}</p>
      {revs.length > 0 && (
        <div className="revbox">
          <h4>{t("mem.revsTitle")} ({revs.length})</h4>
          <ul className="memlist">
            {revs.map((r) => (
              <li key={r.id}>
                <span className="tag">{r.op}/{r.layer}</span> [{r.section}] {r.text}
                <button className="mini" onClick={() => void resolve(r.id, true)}>{t("mem.approve")}</button>
                <button className="mini" onClick={() => void resolve(r.id, false)}>{t("mem.reject")}</button>
              </li>
            ))}
          </ul>
          <p className="hint">{t("mem.revsHint")}</p>
        </div>
      )}
      <div className="memhead">
        <select value={layer} onChange={(e) => setLayer(e.target.value)}>
          <option value="global">global</option>
          <option value="project">project</option>
        </select>
        <span className="dim">{hits.length}{t("mem.entries")}</span>
      </div>
      <ul className="memlist">
        {hits.map((h, i) => (
          <li key={i}>
            <span className="tag">{h.section}</span> {h.text}
            <button className="mini" onClick={() => void del(h)}>{t("mem.del")}</button>
          </li>
        ))}
        {hits.length === 0 && <li className="dim">{t("mem.emptyLayer")}</li>}
      </ul>
      <div className="ruleform">
        <input placeholder={t("mem.sectionPh")} value={section} onChange={(e) => setSection(e.target.value)} />
        <input placeholder={t("mem.rememberPh")} value={text} onChange={(e) => setText(e.target.value)} />
        <button onClick={() => void add()}>{t("mem.add")}</button>
      </div>
      <div className="ruleform">
        <input placeholder={t("mem.recallPh", "keywords to recall (comma separated)")} value={kw} onChange={(e) => setKw(e.target.value)}
          onKeyDown={(e) => { if (e.key === "Enter") void runRecall(); }} />
        <button onClick={() => void runRecall()}>{t("mem.recall", "Recall test")}</button>
      </div>
      {recall !== null && (
        <ul className="memlist">
          {recall.map((h, i) => (
            <li key={i}><span className="tag">{h.section}</span> {h.text}</li>
          ))}
          {recall.length === 0 && <li className="dim">{t("mem.noRecall", "No matching memories")}</li>}
        </ul>
      )}
      <div className="ruleform">
        <button className="mini" onClick={() => void exportAll()}>{t("mem.export")}</button>
        <input placeholder={t("mem.importPathPh")} value={importPath} onChange={(e) => setImportPath(e.target.value)} />
        <button className="mini" onClick={() => void importAll()}>{t("mem.import")}</button>
      </div>
      {msg && <p className="hint">{msg}</p>}
    </div>
  );
}
