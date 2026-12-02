import { createContext, useContext, useState, useCallback } from "react";
import type { ReactNode } from "react";

// 主题（PRD P1 themes）：dark 默认 / light，跟随 localStorage 记忆
type Theme = "dark" | "light";

const Ctx = createContext<{ theme: Theme; setTheme: (t: Theme) => void }>({
  theme: "dark",
  setTheme: () => {},
});

const LS_KEY = "nexa.theme";

function apply(t: Theme) {
  document.documentElement.dataset.theme = t;
}

export function ThemeProvider(props: { children: ReactNode }) {
  const [theme, setThemeState] = useState<Theme>(() => {
    const v = localStorage.getItem(LS_KEY) === "light" ? "light" : "dark";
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