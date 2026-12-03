import { useCallback, useEffect, useRef, useState } from "react";
import { useI18n } from "../i18n";
import { PageHeader } from "./PageHeader";
import * as App from "../../wailsjs/go/main/App";
import { kb } from "../../wailsjs/go/models";

export function KnowledgePanel() {
  const { t } = useI18n();
  const [docs, setDocs] = useState<kb.Doc[]>([]);
  const [name, setName] = useState("");
  const [text, setText] = useState("");
  const [msg, setMsg] = useState("");
  const [search, setSearch] = useState("");
  const [hits, setHits] = useState<kb.Hit[]>([]);
  const fileRef = useRef<HTMLInputElement>(null);

  const load = useCallback(async () => {
    try { setDocs(await App.KbListDocsForTab()); }
    catch (e) { setMsg(String(e)); }
  }, []);
  useEffect(() => { void load(); }, [load]);

  async function add() {
    if (!name.trim() || !text.trim()) { setMsg(t("kb.needNameContent")); return; }
    try {
      await App.KbAddDocForTab(name.trim(), text);
      setMsg(t("kb.saved") + name.trim());
      setName(""); setText("");
      await load();
    } catch (e) { setMsg(String(e)); }
  }

  async function addFile(f: File) {
    const fileText = await f.text();
    try {
      await App.KbAddDocForTab(f.name, fileText);
      setMsg(t("kb.imported") + f.name);
      await load();
    } catch (e) { setMsg(String(e)); }
  }

  async function remove(n: string) {
    try { await App.KbRemoveDocForTab(n); await load(); }
    catch (e) { setMsg(String(e)); }
  }

  async function doSearch() {
    if (!search.trim()) return;
    try { setHits(await App.KbSearchForTab(search, 5)); }
    catch (e) { setMsg(String(e)); }
  }

  return (
    <div className="panel">
      <PageHeader icon="book" title={t("kb.title")} desc={t("kb.hint")} />
      <ul className="memlist">
        {docs.map((d) => (
          <li key={d.name}>
            <span className="tag">{d.chunkCount}{t("kb.chunks")}</span>
            <strong>{d.name}</strong>
            <span className="dim"> dim {d.dim} · {d.updatedAt}</span>
            <button className="mini" onClick={() => void remove(d.name)}>{t("kb.delete")}</button>
          </li>
        ))}
        {docs.length === 0 && <li className="dim">{t("kb.empty")}</li>}
      </ul>
      <div className="ruleform" style={{ flexDirection: "column", alignItems: "stretch", gap: 6 }}>
        <input placeholder={t("kb.namePh")} value={name} onChange={(e) => setName(e.target.value)} />
        <textarea placeholder={t("kb.pastePh")} rows={4} value={text} onChange={(e) => setText(e.target.value)} />
        <div style={{ display: "flex", gap: 6 }}>
          <button onClick={() => void add()}>{t("kb.add")}</button>
          <button onClick={() => fileRef.current?.click()}>{t("kb.import")}</button>
          <input ref={fileRef} type="file" accept=".md,.txt" hidden
            onChange={(e) => { const f = e.target.files?.[0]; if (f) void addFile(f); e.target.value = ""; }} />
        </div>
      </div>
      <div className="ruleform" style={{ marginTop: 8 }}>
        <input placeholder={t("kb.searchPh")} value={search} onChange={(e) => setSearch(e.target.value)}
          onKeyDown={(e) => { if (e.key === "Enter") void doSearch(); }} />
        <button onClick={() => void doSearch()}>{t("kb.search")}</button>
      </div>
      {hits.length > 0 && (
        <div className="kbfound">
          <div className="kbfound-title">{hits.length} hits</div>
          <div className="hitcards">
            {hits.map((h, i) => (
              <div key={i} className="hitcard">
                <div className="hitcard-head">
                  <span className="tag">{h.score.toFixed(3)}</span>
                  <strong>{h.docName}#{h.seq}</strong>
                </div>
                <div className="hitcard-text">{h.text.slice(0, 160)}{h.text.length > 160 ? "…" : ""}</div>
              </div>
            ))}
          </div>
        </div>
      )}
      {msg && <p className="hint">{msg}</p>}
    </div>
  );
}
