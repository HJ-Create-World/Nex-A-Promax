import { useCallback, useEffect, useRef, useState } from "react";
import * as App from "../../wailsjs/go/main/App";
import { kb } from "../../wailsjs/go/models";

export function KnowledgePanel() {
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
    if (!name.trim() || !text.trim()) { setMsg("name and content are required"); return; }
    try {
      await App.KbAddDocForTab(name.trim(), text);
      setMsg("saved " + name.trim());
      setName(""); setText("");
      await load();
    } catch (e) { setMsg(String(e)); }
  }

  async function addFile(f: File) {
    const t = await f.text();
    try {
      await App.KbAddDocForTab(f.name, t);
      setMsg("imported " + f.name);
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
      <h3>Knowledge Base</h3>
      <p className="hint">Documents are chunked and embedded locally; the model retrieves via the knowledge_search tool.</p>
      <ul className="memlist">
        {docs.map((d) => (
          <li key={d.name}>
            <span className="tag">{d.chunkCount} chunks</span>
            <strong>{d.name}</strong>
            <span className="dim"> dim {d.dim} · {d.updatedAt}</span>
            <button className="mini" onClick={() => void remove(d.name)}>delete</button>
          </li>
        ))}
        {docs.length === 0 && <li className="dim">No documents yet.</li>}
      </ul>
      <div className="ruleform" style={{ flexDirection: "column", alignItems: "stretch", gap: 6 }}>
        <input placeholder="document name" value={name} onChange={(e) => setName(e.target.value)} />
        <textarea placeholder="paste content…" rows={4} value={text} onChange={(e) => setText(e.target.value)} />
        <div style={{ display: "flex", gap: 6 }}>
          <button onClick={() => void add()}>Add</button>
          <button onClick={() => fileRef.current?.click()}>Import .md/.txt</button>
          <input ref={fileRef} type="file" accept=".md,.txt" hidden
            onChange={(e) => { const f = e.target.files?.[0]; if (f) void addFile(f); e.target.value = ""; }} />
        </div>
      </div>
      <div className="ruleform" style={{ marginTop: 8 }}>
        <input placeholder="test search…" value={search} onChange={(e) => setSearch(e.target.value)}
          onKeyDown={(e) => { if (e.key === "Enter") void doSearch(); }} />
        <button onClick={() => void doSearch()}>Search</button>
      </div>
      <ul className="memlist">
        {hits.map((h, i) => (
          <li key={i}>
            <span className="tag">{h.score.toFixed(3)}</span>
            <strong>{h.docName}#{h.seq}</strong>
            <span className="dim"> {h.text.slice(0, 80)}…</span>
          </li>
        ))}
      </ul>
      {msg && <p className="hint">{msg}</p>}
    </div>
  );
}
