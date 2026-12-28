"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useEffect, useState } from "react";
import AuthLayout from "../../components/auth-layout";
import Field from "../../components/field";
import { GoogleIcon, KeyIcon } from "../../components/icons";
import { ApiError, call, useApi, useServerURL } from "../../lib/api";
import { useT } from "../../lib/lang";
import { message, waitMessage } from "../../lib/messages";

// SCR-01. Sign in, with a password or with Google (UC-A3, UC-A4). After sign-in, the account's language replaces the device's (UC-A7).
export default function SignIn() {
  const api = useApi();
  const serverURL = useServerURL();
  const router = useRouter();
  const params = useSearchParams();
  const queryClient = useQueryClient();
  const { t, setLang } = useT();
  const [googleError] = useState(() => params.get("error"));
  const [passwordChanged] = useState(() => params.has("password_changed"));
  const [passkeyNote, setPasskeyNote] = useState(false);

  // A refusal from Google (?error=<code>) or a new password (?password_changed, UC-A6 8): shown once, then dropped from the address bar.
  useEffect(() => {
    if (googleError || passwordChanged) window.history.replaceState(null, "", "/sign-in");
  }, [googleError, passwordChanged]);

  const signIn = useMutation({
    mutationFn: (body: { username: string; password: string }) => call(api.POST("/sessions", { body: { ...body, client: "web" } })),
    onSuccess: ({ user }) => {
      queryClient.setQueryData(["me"], user);
      setLang(user.language);
      router.push("/workflows");
    },
    meta: { handles401: true },
  });

  const error = signIn.error;
  const code = error instanceof ApiError ? error.problem.code : googleError;
  const text = !error && !googleError ? null : code === "too_many_attempts" && error instanceof ApiError ? waitMessage(t, error.response.headers.get("Retry-After")) : message(t, code ?? undefined);

  return (
    <AuthLayout panel>
      <h1>{t("signin.title")}</h1>
      <p className="muted">
        {t("signin.newHere")} <Link href="/register">{t("signin.create")}</Link>
      </p>
      {passwordChanged && (
        <p role="status" className="banner banner-success">
          {t("signin.passwordChanged")}
        </p>
      )}
      <form
        aria-describedby={text ? "sign-in-error" : undefined}
        onSubmit={(e) => {
          e.preventDefault();
          const form = new FormData(e.currentTarget);
          signIn.mutate({ username: String(form.get("username")), password: String(form.get("password")) });
        }}
      >
        <Field name="username" label={t("signin.usernameOrEmail")} autoComplete="username" />
        <div className="field">
          <div className="actions-row" style={{ justifyContent: "space-between" }}>
            <label htmlFor="password">{t("signin.password")}</label>
            <Link href="/forgot-password">{t("signin.forgot")}</Link>
          </div>
          <input id="password" name="password" type="password" required autoComplete="current-password" />
        </div>
        {text && (
          <p id="sign-in-error" role="alert" className="banner banner-danger">
            {text}
            {code === "account_not_confirmed" && (
              <>
                {" "}
                <Link href="/check-email">{t("signin.sendNew")}</Link>
              </>
            )}
          </p>
        )}
        <button type="submit" className="btn btn-primary" disabled={signIn.isPending}>
          {signIn.isPending ? t("signin.submitting") : t("signin.submit")}
        </button>
      </form>
      <div className="or">{t("signin.or")}</div>
      <p>
        <a className="btn" href={`${serverURL}/auth/google`}>
          <GoogleIcon />
          {t("signin.google")}
        </a>
      </p>
      <p>
        <button type="button" className="btn" onClick={() => setPasskeyNote(true)}>
          <KeyIcon />
          {t("signin.passkey")}
        </button>
      </p>
      {passkeyNote && (
        <p role="status" className="banner banner-warn">
          {t("signin.passkeyUnavailable")}
        </p>
      )}
    </AuthLayout>
  );
}
