"use client";

import Link from "next/link";
import { useEffect, useRef, useState } from "react";
import ResendLink from "../../components/resend-link";
import { ApiError, call, useApi } from "../../lib/api";
import { message } from "../../lib/messages";

// SCR-04. Confirm account (UC-A2), opened from the email's link /confirm?token=….
// The token is posted, never sent by a GET (3.7 Tokens), and dropped from the address bar.
export default function Confirm() {
  const api = useApi();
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

  return (
    <main>
      <h1>Confirm your account</h1>
      {result === undefined && <p role="status">Checking your link…</p>}
      {(result === "confirmed" || result === "already_confirmed") && (
        <p role="status">
          {result === "confirmed" ? "Your account is confirmed." : message(result)} <Link href="/sign-in">Sign in</Link>
        </p>
      )}
      {result === "link_expired" && (
        <>
          <p role="alert">{message(result)}</p>
          <ResendLink />
        </>
      )}
      {result !== undefined && result !== "confirmed" && result !== "already_confirmed" && result !== "link_expired" && <p role="alert">{message(result)}</p>}
    </main>
  );
}
