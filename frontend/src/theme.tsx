import { createContext, useContext, useState, useCallback } from "react";
import type { ReactNode } from "react";

// 主题（企业简洁风）：light 默认 / dark 可选，跟随 localStorage 记忆
type Theme = "light" | "dark";

const Ctx = createContext<{ theme: Theme; setTheme: (t: Theme) => void }>({
  theme: "light",
  setTheme: () => {},
});

const LS_KEY = "nexa.theme";

function apply(t: Theme) {
  document.documentElement.dataset.theme = t;
}

export function ThemeProvider(props: { children: ReactNode }) {
  const [theme, setThemeState] = useState<Theme>(() => {
    const v = localStorage.getItem(LS_KEY) === "dark" ? "dark" : "light";
    apply(v);
    return v;
  });
  const setTheme = useCallback((t: Theme) => {
    setThemeState(t);
    localStorage.setItem(LS_KEY, t);
    apply(t);
  }, []);
  return <Ctx.Provider value={{ theme, setTheme }}>{props.children}</Ctx.Provider>;
}

export function useTheme() {
  return useContext(Ctx);
}
// ---- F6.2 主题包（ThemePack）：CSS 变量集导入导出 ----
// 导出的 token 集（与 index.css :root 对齐）
export const THEME_TOKENS = [
  "--bg", "--bg2", "--bg3",
  "--fg", "--fg-dim", "--fg-faint",
  "--border", "--border-strong",
  "--accent", "--accent-hover", "--accent-soft",
  "--action", "--action-hover", "--on-accent",
  "--ok", "--ok-bg", "--ok-fg",
  "--warn", "--warn-bg", "--warn-fg",
  "--err", "--err-bg", "--err-fg",
  "--radius", "--radius-sm",
] as const;

export type ThemePack = { name: string; vars: Record<string, string> };

export function exportThemePack(name: string): ThemePack {
  const cs = getComputedStyle(document.documentElement);
  const vars: Record<string, string> = {};
  for (const k of THEME_TOKENS) vars[k] = cs.getPropertyValue(k).trim();
  return { name, vars };
}

export function applyThemePack(pack: ThemePack) {
  const root = document.documentElement;
  for (const [k, v] of Object.entries(pack.vars)) {
    if (THEME_TOKENS.includes(k as never) && v) root.style.setProperty(k, v);
  }
}

export function clearThemePack() {
  const root = document.documentElement;
  for (const k of THEME_TOKENS) root.style.removeProperty(k);
}
