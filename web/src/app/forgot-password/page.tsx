"use client";

import { useMutation } from "@tanstack/react-query";
import Link from "next/link";
import AuthLayout from "../../components/auth-layout";
import Field from "../../components/field";
import { CheckIcon } from "../../components/icons";
import { call, useApi } from "../../lib/api";
import { useT } from "../../lib/lang";

// SCR-05. Forgot password (UC-A6 1 to 4). The answer is the same for any email (3a),
// so whatever happens, the same message is shown.
export default function ForgotPassword() {
  const api = useApi();
  const { t } = useT();
  const request = useMutation({ mutationFn: (email: string) => call(api.POST("/password-reset", { body: { email } })) });
  return (
    <AuthLayout>
      <h1>{t("forgot.title")}</h1>
      <p className="muted">{t("forgot.intro")}</p>
      <form
        className="forgot-form"
        onSubmit={(e) => {
          e.preventDefault();
          request.mutate(String(new FormData(e.currentTarget).get("email")));
        }}
      >
        <Field name="email" label={t("forgot.email")} type="email" autoComplete="email" />
        <button type="submit" className="btn btn-primary" disabled={request.isPending}>
          {request.isPending ? t("forgot.submitting") : t("forgot.submit")}
        </button>
        {(request.isSuccess || request.isError) && (
          <p role="status" className="banner banner-success">
            <CheckIcon />
            {t("forgot.done")}
          </p>
        )}
      </form>
      <p className="auth-links">
        <Link href="/sign-in">{t("forgot.backToSignIn")}</Link>
      </p>
    </AuthLayout>
  );
}
