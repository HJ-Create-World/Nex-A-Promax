import { Fragment, type ReactNode } from "react";

// 轻量 markdown 渲染（零依赖、无 innerHTML、XSS 安全）：
// fenced code / inline code / bold / italic / link / ul-li / heading

function renderInline(text: string, keyBase: string): ReactNode[] {
  const out: ReactNode[] = [];
  const parts = text.split(/(`[^`]+`)/g);
  parts.forEach((part, pi) => {
    if (part.startsWith("`") && part.endsWith("`") && part.length > 2) {
      out.push(<code key={keyBase + "-c" + pi} className="md-code">{part.slice(1, -1)}</code>);
      return;
    }
    const tokens = part.split(/(\*\*[^*]+\*\*|\*[^*]+\*|\[[^\]]+\]\([^\)]+\))/g);
    tokens.forEach((tok, ti) => {
      if (/^\*\*[^*]+\*\*$/.test(tok)) {
        out.push(<strong key={keyBase + "-b" + pi + "-" + ti}>{tok.slice(2, -2)}</strong>);
      } else if (/^\*[^*]+\*$/.test(tok)) {
        out.push(<em key={keyBase + "-i" + pi + "-" + ti}>{tok.slice(1, -1)}</em>);
      } else if (/^\[[^\]]+\]\([^\)]+\)$/.test(tok)) {
        const m = tok.match(/^\[([^\]]+)\]\(([^\)]+)\)$/);
        if (m) out.push(<a key={keyBase + "-a" + pi + "-" + ti} href={m[2]} target="_blank" rel="noreferrer">{m[1]}</a>);
      } else if (tok) {
        out.push(<Fragment key={keyBase + "-t" + pi + "-" + ti}>{tok}</Fragment>);
      }
    });
  });
  return out;
}

export function Markdown({ text }: { text: string }) {
  const lines = text.split("\n");
  const blocks: ReactNode[] = [];
  let codeBuf: string[] | null = null;
  let codeLang = "";
  let listBuf: string[] | null = null;
  let tableBuf: string[] | null = null;
  const flushTable = (key: string) => {
    if (!tableBuf) return;
    const rows = tableBuf.filter((r) => !/^\|[\s:\-|]+\|$/.test(r)); // 跳过分隔行
    if (rows.length) {
      const cells = (r: string) => r.replace(/^\||\|$/g, "").split("|").map((s) => s.trim());
      const [head, ...body] = rows;
      blocks.push(
        <table key={key} className="md-table">
          <thead><tr>{cells(head).map((h, hi) => <th key={key + "-h" + hi}>{renderInline(h, key + "-h" + hi)}</th>)}</tr></thead>
          <tbody>{body.map((r, ri) => <tr key={key + "-r" + ri}>{cells(r).map((d, di) => <td key={key + "-d" + ri + "-" + di}>{renderInline(d, key + "-d" + ri + "-" + di)}</td>)}</tr>)}</tbody>
        </table>
      );
    }
    tableBuf = null;
  };
  const flushList = (key: string) => {
    if (listBuf) {
      blocks.push(<ul key={key}>{listBuf.map((li, i) => <li key={key + "-" + i}>{renderInline(li, key + "-" + i)}</li>)}</ul>);
      listBuf = null;
    }
  };
  lines.forEach((line, li) => {
    const fence = line.match(/^```(\w*)/);
    if (fence) {
      const open = codeBuf === null;
      if (open) { flushList("l" + li); codeBuf = []; codeLang = fence[1] || ""; }
      else {
        const buf = codeBuf as string[];
        blocks.push(<pre key={"p" + li} data-lang={codeLang}><code>{buf.join("\n")}</code></pre>);
        codeBuf = null;
      }
      return;
    }
    if (codeBuf !== null) { codeBuf.push(line); return; }
    const h = line.match(/^(#{1,4})\s+(.*)/);
    if (h) { flushList("l" + li); const Hn = ("h" + h[1].length) as "h1" | "h2" | "h3" | "h4"; blocks.push(<Hn key={"h" + li}>{renderInline(h[2], "h" + li)}</Hn>); return; }
    const li2 = line.match(/^[-*]\s+(.*)/);
    if (li2) { if (!listBuf) listBuf = []; listBuf.push(li2[1]); return; }
    flushList("l" + li);
    // markdown 表格：| a | b | 连续行，第二行是 |---|---| 分隔
    if (/^\|.*\|$/.test(line.trim()) && !codeBuf) {
      if (tableBuf === null) { flushList("l" + li); tableBuf = []; }
      tableBuf.push(line.trim());
      return;
    }
    if (tableBuf !== null) { flushTable("t" + li); }
    if (line.trim() === "") return;
    blocks.push(<p key={"p" + li}>{renderInline(line, "p" + li)}</p>);
  });
  const pend = codeBuf as string[] | null;
  if (pend !== null) blocks.push(<pre key="pend"><code>{pend.join("\n")}</code></pre>);
  flushList("lend");
  flushTable("tend");
  return <div className="md">{blocks}</div>;
}
