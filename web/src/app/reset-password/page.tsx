"use client";

import { useMutation } from "@tanstack/react-query";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import AuthLayout from "../../components/auth-layout";
import Field from "../../components/field";
import { AlertIcon, InfoIcon } from "../../components/icons";
import { ApiError, call, fieldErrors, useApi } from "../../lib/api";
import { useT } from "../../lib/lang";
import { fieldMessage, message } from "../../lib/messages";

// SCR-06. New password (UC-A6 5 to 8), opened from the email's link /reset-password?token=….
// The token is kept in memory and dropped from the address bar (3.7 Tokens).
export default function ResetPassword() {
  const api = useApi();
  const router = useRouter();
  const { t } = useT();
  const [token, setToken] = useState<string | null>();

  useEffect(() => {
    const value = new URLSearchParams(window.location.search).get("token");
    if (value) window.history.replaceState(null, "", "/reset-password");
    queueMicrotask(() => setToken((old) => old ?? value)); // StrictMode runs this twice: keep the first token
  }, []);

  const reset = useMutation({
    mutationFn: (new_password: string) => call(api.POST("/password-reset/confirm", { body: { token: token ?? "", new_password } })),
    onSuccess: () => router.push("/sign-in?password_changed=1"),
  });

  if (token === undefined) return <AuthLayout />;
  const code = token === null ? "link_invalid" : reset.error instanceof ApiError ? reset.error.problem.code : undefined;
  if (code === "link_expired" || code === "link_invalid") {
    return (
      <AuthLayout>
        <h1>{t("reset.title")}</h1>
        <p className="muted">{t("reset.intro")}</p>
        <div className="banner reset-banner tone-danger" role="alert">
          <AlertIcon />
          <p>{code === "link_expired" ? t("reset.expired") : message(t, code)}</p>
          <Link href="/forgot-password">{t("reset.askNew")}</Link>
        </div>
      </AuthLayout>
    );
  }

  const reason = fieldErrors(reset.error).new_password;
  return (
    <AuthLayout>
      <h1>{t("reset.title")}</h1>
      <p className="muted">{t("reset.intro")}</p>
      <p className="banner reset-banner tone-info">
        <InfoIcon />
        {t("reset.signedOut")}
      </p>
      <form
        className="reset-form"
        onSubmit={(e) => {
          e.preventDefault();
          reset.mutate(String(new FormData(e.currentTarget).get("new_password")));
        }}
      >
        <Field
          name="new_password"
          label={t("reset.password")}
          type="password"
          autoComplete="new-password"
          hint={t("register.passwordHint")}
          error={reason !== undefined ? fieldMessage(t, reason, "new_password") : undefined}
        />
        {reset.isError && reason === undefined && (
          <p role="alert" className="banner banner-danger">
            {message(t, code)}
          </p>
        )}
        <button type="submit" className="btn btn-primary" disabled={reset.isPending}>
          {reset.isPending ? t("common.saving") : t("reset.submit")}
        </button>
      </form>
    </AuthLayout>
  );
}
