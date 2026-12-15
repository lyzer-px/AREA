"use client";

import { languages, type Lang } from "../lib/i18n";
import { useT } from "../lib/lang";

// LanguageSwitch is on every screen (UC-A7). The choice applies at once, without losing what was typed.
export default function LanguageSwitch() {
  const { lang, setLang, t } = useT();
  return (
    <select aria-label={t("common.language")} value={lang} onChange={(e) => setLang(e.target.value as Lang)} className="language-switch">
      {languages.map((l) => (
        <option key={l} value={l}>
          {l === "en" ? t("lang.en") : t("lang.fr")}
        </option>
      ))}
    </select>
  );
}
