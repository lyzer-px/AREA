"use client";

import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from "react";
import { defaultLang, langCookie, translate, type Key, type Lang, type Vars } from "./i18n";

type Value = { lang: Lang; setLang: (lang: Lang) => void; t: (key: Key, vars?: Vars) => string };

const LangContext = createContext<Value>({
  lang: defaultLang,
  setLang: () => {},
  t: (key, vars) => translate(defaultLang, key, vars),
});

// LangProvider holds the language in use. It starts from the one the server chose (the cookie, or the browser's),
// so the first screen is already in it; a change is kept on the device for the next visit (UC-A7 4).
export function LangProvider({ initial, children }: { initial: Lang; children: ReactNode }) {
  const [lang, setLangState] = useState<Lang>(initial);
  const setLang = useCallback((next: Lang) => {
    setLangState(next);
    document.cookie = `${langCookie}=${next}; path=/; max-age=31536000; samesite=lax`;
    document.documentElement.lang = next;
  }, []);
  // The root layout's <html> cannot read the language without blocking the page, so it is set here, as soon as the page runs.
  useEffect(() => {
    document.documentElement.lang = lang;
  }, [lang]);
  const value = useMemo<Value>(() => ({ lang, setLang, t: (key, vars) => translate(lang, key, vars) }), [lang, setLang]);
  return <LangContext.Provider value={value}>{children}</LangContext.Provider>;
}

// useT gives the translator of the screen, and the language switch.
export function useT(): Value {
  return useContext(LangContext);
}
