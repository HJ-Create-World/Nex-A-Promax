import { useCallback, useEffect, useState } from "react";
import * as App from "../../wailsjs/go/main/App";
import { daily } from "../../wailsjs/go/models";

export function DailyPanel() {
  const [reports, setReports] = useState<daily.Report[]>([]);
  const [current, setCurrent] = useState<daily.Report | null>(null);
  const [msg, setMsg] = useState("");

  const load = useCallback(async () => {
    try { setReports(await App.DailyReportsForTab(30)); }
    catch (e) { setMsg(String(e)); }
  }, []);
  useEffect(() => { void load(); }, [load]);

  async function view(day: string) {
    try { setCurrent(await App.DailyReportForTab(day)); }
    catch (e) { setMsg(String(e)); }
  }

  async function exportDay(day: string) {
    try {
      const p = await (App.ExportReportForTab as unknown as (d: string) => Promise<string>)(day);
      setMsg("exported: " + p);
    } catch (e) { setMsg(String(e)); }
  }

  async function generate() {
    try {
      await App.DailyGenerateForTab();
      setMsg("generated");
      await load();
    } catch (e) { setMsg(String(e)); }
  }

  return (
    <div className="panel">
      <h3>Daily Reports</h3>
      <p className="hint">Sources are fetched on heartbeat (hourly) and aggregated per day. GitHub trending (go) is enabled.</p>
      <button onClick={() => void generate()}>Generate now</button>
      <ul className="memlist" style={{ marginTop: 8 }}>
        {reports.map((r) => (
          <li key={r.day}>
            <span className="tag">{r.itemCount} items</span>
            <strong>{r.day}</strong>
            <span className="dim"> {r.sources}</span>
            <button className="mini" onClick={() => void view(r.day)}>view</button>
            <button className="mini" onClick={() => void exportDay(r.day)}>export</button>
          </li>
        ))}
        {reports.length === 0 && <li className="dim">No reports yet — click Generate.</li>}
      </ul>
      {current && (
        <pre className="reportpre">{current.content}</pre>
      )}
      {msg && <p className="hint">{msg}</p>}
    </div>
  );
}
