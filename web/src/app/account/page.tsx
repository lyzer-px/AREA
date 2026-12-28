"use client";

import { useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import type { components } from "../../api/schema";
import LanguageSwitch from "../../components/language-switch";
import ThemeSwitch from "../../components/theme-switch";
import NotConnected from "../../components/not-connected";
import Shell from "../../components/shell";
import SignOut from "../../components/sign-out";
import { useT } from "../../lib/lang";

// SCR-17. Account: who is signed in, the language, sign-out for this device, and the parts the API does not
// describe yet (email, Google, passkeys, deletion), which are not shown as working.
export default function Account() {
  const { t } = useT();
  const queryClient = useQueryClient();
  const me = queryClient.getQueryData<components["schemas"]["UserOutput"]>(["me"]);

  return (
    <Shell current="account" title={t("account.title")}>
      <section className="card" aria-labelledby="account-details">
        <h2 id="account-details">{t("account.details")}</h2>
        <dl className="kv">
          <dt>{t("account.username")}</dt>
          <dd>{me?.username ?? "—"}</dd>
          <dt>{t("account.email")}</dt>
          <dd>—</dd>
          <dt>{t("account.role")}</dt>
          <dd>{me ? (me.role === "admin" ? t("account.roleAdmin") : t("account.roleUser")) : "—"}</dd>
        </dl>
      </section>
      <NotConnected />
      <section className="card" aria-labelledby="account-language">
        <h2 id="account-language">{t("account.languageTitle")}</h2>
        <p className="muted">{t("account.languageNote")}</p>
        <LanguageSwitch />
          <ThemeSwitch />
      </section>
      <section className="card" aria-labelledby="account-passkeys">
        <h2 id="account-passkeys">{t("account.passkeys")}</h2>
        <Link href="/account/passkeys">{t("account.managePasskeys")}</Link>
      </section>
      <section className="card" aria-labelledby="account-sign-out">
        <h2 id="account-sign-out">{t("account.signOutTitle")}</h2>
        <p className="muted">{t("account.signOutNote")}</p>
        <SignOut />
      </section>
      <section className="card" aria-labelledby="account-delete">
        <h2 id="account-delete">{t("account.deleteTitle")}</h2>
        <p className="muted">{t("account.deleteNote")}</p>
        <button type="button" className="btn btn-danger-outline" disabled>
          {t("account.deleteTitle")}
        </button>
      </section>
    </Shell>
  );
}
