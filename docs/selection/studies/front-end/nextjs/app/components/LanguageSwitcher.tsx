"use client";

import { useLocale, useTranslations } from "next-intl";
import { useRouter } from "next/navigation";

const languages = [
  { code: "en", name: "English" },
  { code: "fr", name: "Français" },
];

// Stores the choice in a cookie, then asks the server to render the page again.
export default function LanguageSwitcher() {
  const t = useTranslations("lang");
  const locale = useLocale();
  const router = useRouter();

  function choose(code: string) {
    document.cookie = `NEXT_LOCALE=${code}; path=/; max-age=31536000; samesite=lax`;
    router.refresh();
  }

  return (
    <div role="group" aria-label={t("label")}>
      {languages.map((l) => (
        <button key={l.code} type="button" lang={l.code} aria-pressed={locale === l.code} onClick={() => choose(l.code)}>
          {l.name}
        </button>
      ))}
    </div>
  );
}
