"use client";

import { useMutation } from "@tanstack/react-query";
import Link from "next/link";
import { useRouter } from "next/navigation";
import AuthLayout from "../../components/auth-layout";
import Field from "../../components/field";
import { ApiError, call, fieldErrors, useApi } from "../../lib/api";
import { useT } from "../../lib/lang";
import { fieldMessage, message } from "../../lib/messages";

type Body = { username: string; email: string; password: string };

// SCR-02. Register (UC-A1). An email already used answers 202 like a success (4b).
export default function Register() {
  const api = useApi();
  const router = useRouter();
  const { t } = useT();
  const register = useMutation({
    mutationFn: (body: Body) => call(api.POST("/account", { body })),
    onSuccess: (_, body) => router.push(`/check-email?email=${encodeURIComponent(body.email)}`),
  });

  const error = register.error;
  const code = error instanceof ApiError ? error.problem.code : undefined;
  const reasons = fieldErrors(error);
  const fieldError = (name: string) =>
    code === "username_taken" && name === "username" ? message(t, code) : reasons[name] !== undefined ? fieldMessage(t, reasons[name], name) : undefined;
  const formError = error && code !== "username_taken" && Object.keys(reasons).length === 0 ? message(t, code) : undefined;

  return (
    <AuthLayout>
      <h1>{t("register.title")}</h1>
      <p className="muted">
        {t("register.already")} <Link href="/sign-in">{t("signin.submit")}</Link>
      </p>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          const form = new FormData(e.currentTarget);
          register.mutate({ username: String(form.get("username")), email: String(form.get("email")), password: String(form.get("password")) });
        }}
      >
        <Field name="username" label={t("register.username")} autoComplete="username" hint={t("register.usernameHint")} error={fieldError("username")} />
        <Field name="email" label={t("register.email")} type="email" autoComplete="email" hint={t("register.emailHint")} error={fieldError("email")} />
        <Field name="password" label={t("register.password")} type="password" autoComplete="new-password" hint={t("register.passwordHint")} error={fieldError("password")} />
        {formError && (
          <p role="alert" className="banner banner-danger">
            {formError}
          </p>
        )}
        <button type="submit" className="btn btn-primary" disabled={register.isPending}>
          {register.isPending ? t("register.submitting") : t("register.submit")}
        </button>
      </form>
      <p className="field-hint">{t("register.footnote")}</p>
    </AuthLayout>
  );
}
