"use client";

import Shell from "../../../components/shell";
import NotConnected from "../../../components/not-connected";
import { useT } from "../../../lib/lang";

// SCR-18. Passkeys: sign in without a password. The API does not describe them yet (3.6), so nothing is listed.
export default function Passkeys() {
  const { t } = useT();
  return (
    <Shell
      current="account"
      title={t("passkeys.title")}
      crumbs={[{ label: t("nav.account"), href: "/account" }, { label: t("passkeys.title") }]}
      actions={
        <button type="button" className="btn btn-primary" disabled>
          {t("passkeys.add")}
        </button>
      }
    >
      <NotConnected />
      <div className="empty card">
        <p>
          <strong>{t("passkeys.empty")}</strong>
        </p>
        <p className="muted">{t("passkeys.emptyHint")}</p>
      </div>
    </Shell>
  );
}
