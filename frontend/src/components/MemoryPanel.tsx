import { useCallback, useEffect, useState } from "react";
import * as App from "../../wailsjs/go/main/App";
import { memory } from "../../wailsjs/go/models";

export function MemoryPanel() {
  const [layer, setLayer] = useState("project");
  const [hits, setHits] = useState<memory.Hit[]>([]);
  const [section, setSection] = useState("");
  const [text, setText] = useState("");
  const [msg, setMsg] = useState("");

  const load = useCallback(async (l: string) => {
    try { setHits(await App.ListMemoryForTab(l)); } catch (e) { setMsg(String(e)); }
  }, []);
  useEffect(() => { void load(layer); }, [layer, load]);

  async function add() {
    if (!text.trim()) return;
    try {
      await App.AddMemoryForTab(layer, section.trim() || "general", text.trim());
      setText(""); setMsg("saved");
      await load(layer);
    } catch (e) { setMsg(String(e)); }
  }

  async function del(h: memory.Hit) {
    try {
      await App.DeleteMemoryForTab(h.layer, h.text);
      await load(layer);
    } catch (e) { setMsg(String(e)); }
  }

  return (
    <div className="panel">
      <h3>Memory (MEMORY.md)</h3>
      <p className="hint">Top-5 keyword matches are injected into every turn. Global = all sessions; project = this workspace only.</p>
      <div className="memhead">
        <select value={layer} onChange={(e) => setLayer(e.target.value)}>
          <option value="global">global</option>
          <option value="project">project</option>
        </select>
        <span className="dim">{hits.length} entries</span>
      </div>
      <ul className="memlist">
        {hits.map((h, i) => (
          <li key={i}>
            <span className="tag">{h.section}</span> {h.text}
            <button className="mini" onClick={() => void del(h)}>del</button>
          </li>
        ))}
        {hits.length === 0 && <li className="dim">Empty layer.</li>}
      </ul>
      <div className="ruleform">
        <input placeholder="section" style={{ maxWidth: 120 }} value={section} onChange={(e) => setSection(e.target.value)} />
        <input placeholder="remember that…" value={text} onChange={(e) => setText(e.target.value)} />
        <button onClick={() => void add()}>Add</button>
      </div>
      {msg && <p className="hint">{msg}</p>}
    </div>
  );
}
