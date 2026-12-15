"use client";

import Link from "next/link";
import type { ReactNode } from "react";
import { useT } from "../lib/lang";
import LanguageSwitch from "./language-switch";
import Logo from "./logo";
import ThemeSwitch from "./theme-switch";

// AuthLayout frames the visitor screens (SCR-01 to SCR-06). Sign in shows the brand panel on a wide screen;
// the other screens have the brand at the top, and the language switch on every one (UC-A7).
export default function AuthLayout({ panel = false, children }: { panel?: boolean; children?: ReactNode }) {
  const { t } = useT();
  return (
    <div className={panel ? "auth auth-with-panel" : "auth"}>
      <a className="skip-link" href="#content">
        {t("common.skip")}
      </a>
      {panel && (
        <aside className="auth-brand">
          <Link href="/sign-in" className="brand">
            <Logo />
            {t("app.name")}
          </Link>
          <div>
            <h1>{t("auth.tagline")}</h1>
            <p>{t("auth.intro")}</p>
          </div>
          <small>{t("auth.footer")}</small>
        </aside>
      )}
      <main id="content" className="auth-main" tabIndex={-1}>
        <div className="auth-top">
          <Link href="/sign-in" className="brand auth-top-brand">
            <Logo />
            {t("app.name")}
          </Link>
          <LanguageSwitch />
          <ThemeSwitch />
        </div>
        <div className="auth-column">{children}</div>
      </main>
    </div>
  );
}
