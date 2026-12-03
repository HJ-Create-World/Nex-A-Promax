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