"use client";

import { useSearchParams } from "next/navigation";
import Link from "next/link";
import AuthLayout from "../../components/auth-layout";
import { MailIcon } from "../../components/icons";
import ResendLink from "../../components/resend-link";
import { useT } from "../../lib/lang";

// **text** is shown in bold, as in the mockup.
function emphasis(text: string) {
  return text.split(/\*\*(.+?)\*\*/).map((part, i) => (i % 2 ? <strong key={i}>{part}</strong> : part));
}

// SCR-03. Check your email (UC-A1, UC-A2 3a). The address comes from the registration, in the address bar.
export default function CheckEmail() {
  const { t } = useT();
  const email = useSearchParams().get("email") ?? "";
  return (
    <AuthLayout>
      <span className="mail-tile">
        <MailIcon />
      </span>
      <h1>{t("checkEmail.title")}</h1>
      <p>{emphasis(email ? t("checkEmail.sent", { email }) : t("checkEmail.sentAnon"))}</p>
      <ResendLink email={email} heading={t("checkEmail.noEmail")} hint={t("checkEmail.noEmailHint")} />
      <p className="auth-links">
        <Link href="/sign-in">{t("checkEmail.back")}</Link>
      </p>
    </AuthLayout>
  );
}
