import { ListKbCitationsForTab } from "../../wailsjs/go/main/App";
import { kb } from "../../wailsjs/go/models";
import { useState } from "react";

// 从文本提取【知识N】编号（去重保序）
export function extractCitations(text: string): number[] {
  const out: number[] = [];
  const re = /`【知识(\d+)】`/g;
  let m: RegExpExecArray | null;
  while ((m = re.exec(text)) !== null) {
    const n = Number(m[1]);
    if (!out.includes(n)) out.push(n);
  }
  return out;
}

type Cites = Record<number, kb.Hit>;

// 气泡下方的引用 chips：编号 → hover 展示 doc#seq + 原文片段
export function CitationChips({ tabId, text }: { tabId: string; text: string }) {
  const nums = extractCitations(text);
  const [cites, setCites] = useState<Cites | null>(null);
  if (nums.length === 0) return null;
  const load = () => {
    if (cites) return;
    ListKbCitationsForTab(tabId)
      .then((r) => setCites(r as Cites))
      .catch(() => setCites({}));
  };
  return (
    <div className="cites" onMouseEnter={load}>
      {nums.map((n) => {
        const h = cites?.[n];
        return (
          <span key={n} className="cite-chip" title={h ? h.docName + " #" + h.seq + "\n" + h.text : "loading…"}>
            【知识{n}】{h ? " " + h.docName + " #" + h.seq : ""}
          </span>
        );
      })}
    </div>
  );
}