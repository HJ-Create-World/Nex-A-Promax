// 统一线性图标体系：24 viewBox，stroke 1.8 currentColor，无填充（替换 emoji）
const ICONS: Record<string, string> = {
  terminal: '<path d="M4 5h16v14H4z"/><path d="M7 9l3 3-3 3M12.5 15H17"/>',
  pulse: '<path d="M3 12h4l2-6 4 12 2-6h6"/>',
  grid: '<rect x="4" y="4" width="7" height="7" rx="1"/><rect x="13" y="4" width="7" height="7" rx="1"/><rect x="4" y="13" width="7" height="7" rx="1"/><rect x="13" y="13" width="7" height="7" rx="1"/>',
  lang: '<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c2.8 2.6 4 5.6 4 9s-1.2 6.4-4 9c-2.8-2.6-4-5.6-4-9s1.2-6.4 4-9z"/>',
  slides: '<rect x="4" y="5" width="16" height="11" rx="1"/><path d="M12 16v3M8.5 20h7"/>',
  book: '<path d="M5 4h6a2 2 0 0 1 2 2v14a2 2 0 0 0-2-2H5z"/><path d="M19 4h-6a2 2 0 0 0-2 2v14a2 2 0 0 1 2-2h6z"/>',
  note: '<path d="M6 3h9l4 4v14H6z"/><path d="M15 3v4h4M9 12h7M9 16h7"/>',
  news: '<rect x="4" y="4" width="16" height="16" rx="2"/><path d="M8 9h8M8 13h8M8 17h5"/>',
  close: '<path d="M6 6l12 12M18 6L6 18"/>',
  user: '<circle cx="12" cy="8" r="3.5"/><path d="M5.5 20a6.5 6.5 0 0 1 13 0"/>',
  chev: '<path d="M8 10l4 4 4-4"/>',
  gear: '<path d="M12 8.6a3.4 3.4 0 1 0 0 6.8 3.4 3.4 0 0 0 0-6.8Z"/><path d="M10.6 2.5h2.8l.4 2.1a7.6 7.6 0 0 1 1.8.75l1.8-1.2 2 2-1.2 1.8c.32.56.57 1.17.75 1.8l2.1.4v2.8l-2.1.4a7.6 7.6 0 0 1-.75 1.8l1.2 1.8-2 2-1.8-1.2a7.6 7.6 0 0 1-1.8.75l-.4 2.1h-2.8l-.4-2.1a7.6 7.6 0 0 1-1.8-.75l-1.8 1.2-2-2 1.2-1.8a7.6 7.6 0 0 1-.75-1.8l-2.1-.4v-2.8l2.1-.4c.18-.63.43-1.24.75-1.8L4.4 6.15l2-2 1.8 1.2a7.6 7.6 0 0 1 1.8-.75l.4-2.1Z"/>',
  sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2v3M12 19v3M2 12h3M19 12h3M4.9 4.9l2.1 2.1M17 17l2.1 2.1M19.1 4.9L17 7M7 17l-2.1 2.1"/>',
  moon: '<path d="M20 13.5A8 8 0 0 1 10.5 4a8 8 0 1 0 9.5 9.5z"/>',
  chart: '<path d="M4 20V10M10 20V4M16 20v-7M21 20H3"/>',
  table: '<rect x="3.5" y="4" width="17" height="16" rx="1.5"/><path d="M3.5 9.5h17M9 9.5V20"/>',
  search: '<circle cx="10.5" cy="10.5" r="6.5"/><path d="M15.5 15.5L21 21"/>',
  back: '<path d="M14.5 5.5L8 12l6.5 6.5"/>',
  up: '<path d="M12 19V5M6 11l6-6 6 6"/>',
  down: '<path d="M12 5v14M6 13l6 6 6-6"/>',
  copy: '<rect x="9" y="9" width="11" height="11" rx="1.5"/><path d="M5 15V5a1 1 0 0 1 1-1h10"/>',
  bot: '<rect x="4" y="8" width="16" height="11" rx="2"/><path d="M12 8V4M8 4h8M9 13h.01M15 13h.01"/>',
  key: '<circle cx="8" cy="14" r="4"/><path d="M11 11L20 2M16 6l3 3"/>',
  lock: '<rect x="5" y="11" width="14" height="9" rx="1.5"/><path d="M8 11V8a4 4 0 0 1 8 0v3"/>',
  warn: '<path d="M12 3L2.5 20h19z"/><path d="M12 10v4M12 17h.01"/>',
};

export type IconName = keyof typeof ICONS & string;

export function Icon(props: { name: IconName; size?: number; className?: string }) {
  const s = props.size ?? 16;
  return (
    <svg
      width={s} height={s} viewBox="0 0 24 24"
      fill="none" stroke="currentColor" strokeWidth={1.8}
      strokeLinecap="round" strokeLinejoin="round"
      className={props.className} aria-hidden="true"
      dangerouslySetInnerHTML={{ __html: ICONS[props.name] ?? "" }}
    />
  );
}