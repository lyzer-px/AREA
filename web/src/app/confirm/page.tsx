"use client";

import Link from "next/link";
import { useEffect, useRef, useState } from "react";
import AuthLayout from "../../components/auth-layout";
import ResendLink from "../../components/resend-link";
import { ApiError, call, useApi } from "../../lib/api";
import { useT } from "../../lib/lang";

// SCR-04. Confirm account (UC-A2), opened from the email's link /confirm?token=….
// The token is posted, never sent by a GET (3.7 Tokens), and dropped from the address bar.
export default function Confirm() {
  const api = useApi();
  const { t } = useT();
  const sent = useRef(false);
  const [result, setResult] = useState<string>();

  useEffect(() => {
    if (sent.current) return; // React runs this effect twice in StrictMode: post once
    sent.current = true;
    const token = new URLSearchParams(window.location.search).get("token");
    window.history.replaceState(null, "", "/confirm");
    if (!token) {
      queueMicrotask(() => setResult("link_invalid"));
      return;
    }
    call(api.POST("/account/confirm", { body: { token } })).then(
      () => setResult("confirmed"),
      (e: unknown) => setResult(e instanceof ApiError ? e.problem.code : ""),
    );
  }, [api]);

  const done = (title: string, hint: string) => (
    <div className="banner banner-success" role="status">
      <p>
        <strong>{title}</strong>
      </p>
      <p>{hint}</p>
      <p>
        <Link href="/sign-in">{t("confirm.signIn")}</Link>
      </p>
    </div>
  );

  return (
    <AuthLayout>
      <h1>{t("confirm.title")}</h1>
      {result === undefined && (
        <div role="status" aria-busy="true">
          <p>{t("confirm.checking")}</p>
          <p className="muted">{t("confirm.checkingHint")}</p>
        </div>
      )}
      {result === "confirmed" && done(t("confirm.doneTitle"), t("confirm.doneHint"))}
      {result === "already_confirmed" && done(t("confirm.alreadyTitle"), t("confirm.alreadyHint"))}
      {result === "link_expired" && (
        <>
          <div className="banner banner-warn" role="alert">
            <p>
              <strong>{t("confirm.expiredTitle")}</strong>
            </p>
            <p>{t("confirm.expiredHint")}</p>
          </div>
          <ResendLink />
        </>
      )}
      {result !== undefined && !["confirmed", "already_confirmed", "link_expired"].includes(result) && (
        <div className="banner banner-danger" role="alert">
          <p>
            <strong>{t("confirm.invalidTitle")}</strong>
          </p>
          <p>{t("confirm.invalidHint")}</p>
        </div>
      )}
    </AuthLayout>
  );
}
