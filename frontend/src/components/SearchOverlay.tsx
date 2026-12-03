import { useState } from "react";
import { useI18n } from "../i18n";

// Highlight 大小写不敏感关键词高亮（纯元素切分，无 innerHTML）
function Highlight({ text, q }: { text: string; q: string }) {
  const needle = q.trim();
  if (!needle) return <>{text}</>;
  const lower = text.toLowerCase();
  const nl = needle.toLowerCase();
  const parts: React.ReactNode[] = [];
  let i = 0, k = 0;
  while (true) {
    const hit = lower.indexOf(nl, i);
    if (hit < 0) { parts.push(text.slice(i)); break; }
    if (hit > i) parts.push(text.slice(i, hit));
    parts.push(<mark key={k++}>{text.slice(hit, hit + needle.length)}</mark>);
    i = hit + needle.length;
  }
  return <>{parts}</>;
}
import { GlobalSearchForTab } from "../../wailsjs/go/main/App";
import { search } from "../../wailsjs/go/models";

export function SearchOverlay({ tabId, onClose, onJump }: {
  tabId: string;
  onClose: () => void;
  onJump: (tabId: string) => void;
}) {
  const { t } = useI18n();
  const [q, setQ] = useState("");
  const [res, setRes] = useState<search.Result | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  const run = async () => {
    if (!q.trim()) return;
    setBusy(true);
    setError("");
    try {
      const r = await (GlobalSearchForTab as unknown as (id: string, query: string) => Promise<search.Result>)(tabId, q);
      setRes(r);
    } catch (e) {
      setError(String(e));
    }
    setBusy(false);
  };

  return (
    <div className="overlay" onClick={onClose}>
      <div className="panel searchpanel" onClick={(e) => e.stopPropagation()}>
        <div className="searchbar">
          <input autoFocus placeholder={t("search.placeholder")} value={q}
            onChange={(e) => setQ(e.target.value)}
            onKeyDown={(e) => { if (e.key === "Enter") void run(); }} />
          <button className="mini" disabled={busy} onClick={() => void run()}>{busy ? "..." : t("search.run")}</button>
          <button className="ghostbtn" onClick={onClose}>{t("search.close")}</button>
        </div>
        {error && <p className="dim">{error}</p>}
        {res && (
          <div className="searchres">
            <p className="dim">{res.total}{t("search.hits")}</p>
            {Object.entries(res.groups || {}).map(([tab, hits]) => (
              <div key={tab} className="searchgroup">
                <h4 onClick={() => { onJump(tab); onClose(); }} title={t("search.jumpTip")}>{tab} ({hits.length})</h4>
                {hits.map((h: search.Hit, i: number) => (
                  <p key={i} className="searchhit">
                    <span className={"role-" + h.role}>{h.role}</span> <Highlight text={h.snippet || ""} q={q} />
                  </p>
                ))}
              </div>
            ))}
            {res.total === 0 && <p className="dim">{t("search.none")}</p>}
          </div>
        )}
      </div>
    </div>
  );
}
