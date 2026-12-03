import { useCallback, useEffect, useState } from "react";
import { useI18n } from "../i18n";
import { PageHeader } from "./PageHeader";
import * as App from "../../wailsjs/go/main/App";
import { store } from "../../wailsjs/go/models";

function today(): string {
  return new Date().toISOString().slice(0, 10);
}
function daysAgo(n: number): string {
  const d = new Date(Date.now() - n * 86400000);
  return d.toISOString().slice(0, 10);
}

export function UsagePanel() {
  const { t } = useI18n();
  const [rows, setRows] = useState<store.UsageDay[]>([]);
  const [msg, setMsg] = useState("");

  const load = useCallback(async () => {
    try { setRows(await App.UsageSummaryForTab(daysAgo(29), today())); }
    catch (e) { setMsg(String(e)); }
  }, []);
  useEffect(() => { void load(); }, [load]);

  const total = rows.reduce(
    (acc, r) => ({
      in: acc.in + Number(r.inputTokens),
      out: acc.out + Number(r.outputTokens),
      reasoning: acc.reasoning + Number(r.reasoningTokens),
    }),
    { in: 0, out: 0, reasoning: 0 },
  );
  const maxTok = Math.max(1, ...rows.map((r) => Number(r.inputTokens) + Number(r.outputTokens) + Number(r.reasoningTokens)));

  return (
    <div className="panel">
      <PageHeader icon="chart" title={t("usage.title")} desc={t("usage.hint")} />
      <div className="usetotal">
        <span className="tag">input {total.in.toLocaleString()}</span>
        <span className="tag">output {total.out.toLocaleString()}</span>
        <span className="tag">reasoning {total.reasoning.toLocaleString()}</span>
      </div>
      {rows.length === 0 && <p className="dim">{t("usage.empty")}</p>}
      <ul className="uselist">
        {rows.map((r) => {
          const tok = Number(r.inputTokens) + Number(r.outputTokens) + Number(r.reasoningTokens);
          return (
            <li key={r.day + r.model}>
              <span className="dim">{r.day}</span>
              <span className="tag">{r.model}</span>
              <span className="bar"><span style={{ width: Math.round((tok / maxTok) * 100) + "%" }} /></span>
              <span className="dim">{tok.toLocaleString()}</span>
            </li>
          );
        })}
      </ul>
      {msg && <p className="hint">{msg}</p>}
    </div>
  );
}
