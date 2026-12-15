"use client";

import AuthLayout from "../../components/auth-layout";
import ResendLink from "../../components/resend-link";
import { useT } from "../../lib/lang";

// SCR-03. Check your email (UC-A1, UC-A2 3a).
export default function CheckEmail() {
  const { t } = useT();
  return (
    <AuthLayout>
      <h1>{t("checkEmail.title")}</h1>
      <p>{t("checkEmail.sent")}</p>
      <h2>{t("checkEmail.noEmail")}</h2>
      <p className="muted">{t("checkEmail.noEmailHint")}</p>
      <ResendLink />
    </AuthLayout>
  );
}
