"use client";

import Link from "next/link";
import { type ReactNode, useEffect, useRef, useState } from "react";
import AuthLayout from "../../components/auth-layout";
import { AlertIcon, ClockIcon, ConfirmedIcon, InfoIcon } from "../../components/icons";
import ResendLink from "../../components/resend-link";
import { ApiError, call, useApi } from "../../lib/api";
import { useT } from "../../lib/lang";

type Tone = "neutral" | "success" | "info" | "warn" | "danger";

// One result card (SCR-04). The page shows the card for the state it is in.
function StateCard({
  tone,
  icon,
  title,
  role,
  busy,
  children,
}: {
  tone: Tone;
  icon: ReactNode;
  title: string;
  role: "status" | "alert";
  busy?: boolean;
  children?: ReactNode;
}) {
  return (
    <section className={`state-card tone-${tone}`} role={role} aria-busy={busy || undefined}>
      <span className="state-icon" aria-hidden="true">
        {icon}
      </span>
      <h2>{title}</h2>
      {children}
    </section>
  );
}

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

  return (
    <AuthLayout>
      <div className="state-stage">
        <h1 className="visually-hidden">{t("confirm.title")}</h1>
      {result === undefined && (
        <StateCard tone="neutral" icon={<ClockIcon />} title={t("confirm.checking")} role="status" busy>
          <p className="state-text">{t("confirm.checkingHint")}</p>
          <span className="state-progress" aria-hidden="true" />
        </StateCard>
      )}
      {result === "confirmed" && (
        <StateCard tone="success" icon={<ConfirmedIcon />} title={t("confirm.doneTitle")} role="status">
          <p className="state-text">{t("confirm.doneHint")}</p>
          <Link className="btn btn-primary state-action" href="/sign-in">
            {t("confirm.signIn")}
          </Link>
        </StateCard>
      )}
      {result === "already_confirmed" && (
        <StateCard tone="info" icon={<InfoIcon />} title={t("confirm.alreadyTitle")} role="status">
          <p className="state-text">{t("confirm.alreadyHint")}</p>
          <Link className="btn btn-primary state-action" href="/sign-in">
            {t("confirm.signIn")}
          </Link>
        </StateCard>
      )}
      {result === "link_expired" && (
        <StateCard tone="warn" icon={<ClockIcon />} title={t("confirm.expiredTitle")} role="alert">
          <p className="state-text">{t("confirm.expiredHint")}</p>
          <ResendLink bare />
        </StateCard>
      )}
      {result !== undefined && !["confirmed", "already_confirmed", "link_expired"].includes(result) && (
        <StateCard tone="danger" icon={<AlertIcon />} title={t("confirm.invalidTitle")} role="alert">
          <p className="state-text">{t("confirm.invalidHint")}</p>
          <Link className="state-link" href="/sign-in">
            {t("confirm.back")}
          </Link>
        </StateCard>
      )}
      </div>
    </AuthLayout>
  );
}
