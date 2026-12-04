import { useTranslation } from "react-i18next";
import { languages } from "../i18n";

export default function LanguageSwitcher() {
  const { t, i18n } = useTranslation();
  return (
    <div role="group" aria-label={t("lang.label")}>
      {languages.map((l) => (
        <button
          key={l.code}
          type="button"
          lang={l.code}
          aria-pressed={i18n.language === l.code}
          onClick={() => void i18n.changeLanguage(l.code)}
        >
          {l.name}
        </button>
      ))}
    </div>
  );
}
