"use client";

import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from "react";
import { themeCookie, type Theme } from "./i18n";

type Value = { theme: Theme; setTheme: (theme: Theme) => void };

const ThemeContext = createContext<Value>({ theme: "system", setTheme: () => {} });

// ThemeProvider holds the theme in use. It starts from the one the server read from the device, so the first screen
// already has it. System leaves the page to the device's setting (the CSS media query); light and dark set it.
export function ThemeProvider({ initial, children }: { initial: Theme; children: ReactNode }) {
  const [theme, setThemeState] = useState<Theme>(initial);
  const setTheme = useCallback((next: Theme) => {
    setThemeState(next);
    document.cookie = `${themeCookie}=${next}; path=/; max-age=31536000; samesite=lax`;
  }, []);
  useEffect(() => {
    if (theme === "system") delete document.documentElement.dataset.theme;
    else document.documentElement.dataset.theme = theme;
  }, [theme]);
  const value = useMemo<Value>(() => ({ theme, setTheme }), [theme, setTheme]);
  return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
}

// useTheme gives the theme in use, and the switch that changes it.
export function useTheme(): Value {
  return useContext(ThemeContext);
}

