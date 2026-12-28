"use client";

import { useT } from "../lib/lang";

// The workflow statuses of 4.1 Shared elements: a symbol and a word, never colour alone.
export function WorkflowStatus({ status }: { status: "complete" | "draft" | "invalid" }) {
  const { t } = useT();
  if (status === "complete")
    return (
      <span className="pill pill-success">
        <span aria-hidden="true">✓</span> {t("status.complete")}
      </span>
    );
  if (status === "draft")
    return (
      <span className="pill pill-warn">
        <span aria-hidden="true">○</span> {t("status.draft")}
      </span>
    );
  return (
    <span className="pill pill-danger">
      <span aria-hidden="true">✕</span> {t("status.invalid")}
    </span>
  );
}

// The outcome of a run, with its symbol and word.
export function RunOutcome({ outcome }: { outcome: "running" | "succeeded" | "partial" | "failed" | "stopped" }) {
  const { t } = useT();
  const shown = {
    running: { cls: "pill pill-accent", symbol: "●", word: t("status.running") },
    succeeded: { cls: "pill pill-success", symbol: "✓", word: t("status.succeeded") },
    partial: { cls: "pill pill-warn", symbol: "◖", word: t("status.partial") },
    failed: { cls: "pill pill-danger", symbol: "✕", word: t("status.failed") },
    stopped: { cls: "pill", symbol: "■", word: t("status.stopped") },
  }[outcome];
  return (
    <span className={shown.cls}>
      <span aria-hidden="true">{shown.symbol}</span> {shown.word}
    </span>
  );
}
