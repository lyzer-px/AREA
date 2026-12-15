"use client";

import { themes, type Theme } from "../lib/i18n";
import { useT } from "../lib/lang";
import { useTheme } from "../lib/theme";

// ThemeSwitch sits beside the language switch on every screen. The choice applies at once.
export default function ThemeSwitch() {
  const { theme, setTheme } = useTheme();
  const { t } = useT();
  return (
    <select aria-label={t("common.theme")} value={theme} onChange={(e) => setTheme(e.target.value as Theme)} className="language-switch">
      {themes.map((th) => (
        <option key={th} value={th}>
          {t(`theme.${th}`)}
        </option>
      ))}
    </select>
  );
}
