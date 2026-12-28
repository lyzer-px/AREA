"use client";

import { useQuery } from "@tanstack/react-query";
import { useParams } from "next/navigation";
import type { components } from "../../../api/schema";
import QueryState from "../../../components/query-state";
import Shell from "../../../components/shell";
import { RunOutcome } from "../../../components/status";
import { call, useApi } from "../../../lib/api";
import { useT } from "../../../lib/lang";
import { when } from "../../../lib/when";

type Step = components["schemas"]["RunStepView"];
type Services = components["schemas"]["ServiceSummary"][];

const clock = (iso: string) =>
  new Date(iso).toLocaleTimeString("en-GB", {
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
    hourCycle: "h23",
  });

// The step's time: one time when it took under a second, a range otherwise, a dash when it did not run.
function stepTime(s: Step) {
  if (!s.started_at || !s.finished_at)
    return s.finished_at ? clock(s.finished_at) : "—";
  const [a, b] = [clock(s.started_at), clock(s.finished_at)];
  return a === b ? a : `${a} – ${b}`;
}

// The names people read, from the catalogue: "Gmail · New mail"; the IDs while it loads.
function opName(services: Services | undefined, s: Step) {
  const svc = services?.find((x) => x.id === s.service);
  const op = s.action
    ? svc?.actions?.find((x) => x.id === s.action)
    : svc?.reactions?.find((x) => x.id === s.reaction);
  return `${svc?.name ?? s.service} · ${op?.name ?? s.action ?? s.reaction}`;
}

const stepIcon = { succeeded: "✓", failed: "✕", not_run: "–" } as const;

// SCR-11. Run (UC-W9): each node in the order it ended, never the data the nodes published.
// shortcut: Reload refetches; live steps (GET /runs/{id}/events, ADR 0009) come with the ProgressHub ticket.
export default function Run() {
  const api = useApi();
  const { t, lang } = useT();
  const { id } = useParams<{ id: string }>();
  const run = useQuery({
    queryKey: ["run", id],
    queryFn: () => call(api.GET("/runs/{id}", { params: { path: { id } } })),
  });
  const services =
    useQuery({
      queryKey: ["services"],
      queryFn: () => call(api.GET("/services")),
    }).data?.services ?? undefined;
  const r = run.data?.run;
  const seconds = r?.finished_at
    ? ((Date.parse(r.finished_at) - Date.parse(r.started_at)) / 1000).toFixed(1)
    : null;
  const failed = (r?.steps ?? []).filter((s) => s.outcome === "failed").length;
  const outcomeOf = (s: Step) =>
    s.outcome === "succeeded"
      ? t("run.stepSucceeded")
      : s.outcome === "failed"
        ? t("run.stepFailed")
        : t("run.stepNotRun");
  const what = (s: Step) =>
    s.type === "condition"
      ? `${t("run.condition")} · ${s.node}`
      : s.action
        ? `${t("run.trigger")} · ${opName(services, s)}`
        : opName(services, s);

  return (
    <Shell
      current="workflows"
      title={r ? when(t, lang, r.started_at) : t("run.title")}
      subtitle={
        r &&
        t("run.triggered", {
          trigger: r.triggered_by,
          duration:
            seconds === null
              ? t("run.running")
              : t("runs.seconds", { seconds }),
        })
      }
      crumbs={[
        { label: t("workflows.title"), href: "/workflows" },
        ...(r
          ? [
              { label: r.workflow_name, href: `/workflows/${r.workflow_id}` },
              {
                label: t("runs.title"),
                href: `/workflows/${r.workflow_id}/runs`,
              },
            ]
          : []),
        { label: t("run.title") },
      ]}
      actions={
        r && (
          <>
            {r.outcome === "running" && (
              <button
                type="button"
                className="btn"
                onClick={() => run.refetch()}
                disabled={run.isFetching}
              >
                {t("run.reload")}
              </button>
            )}
            <span className="run-outcome">
              {r.outcome === "partial" ? (
                <span className="pill pill-warn">
                  <span aria-hidden="true">◖</span>{" "}
                  {t(failed === 1 ? "run.partialOne" : "run.partialMany", {
                    count: failed,
                  })}
                </span>
              ) : (
                <RunOutcome outcome={r.outcome} />
              )}
              {r.stop_reason && <span className="muted"> {r.stop_reason}</span>}
            </span>
          </>
        )
      }
    >
      <QueryState query={run} />
      {r && (
        <>
          <ol className="run-steps">
            {(r.steps ?? []).map((s) => (
              <li
                key={s.node}
                className={`step run-step run-step-${s.outcome}`}
              >
                <span className="run-step-icon" aria-hidden="true">
                  {stepIcon[s.outcome]}
                </span>
                <div>
                  <strong>{what(s)}</strong>
                  <span className="run-step-outcome">
                    {outcomeOf(s)}
                    {s.branch &&
                      ` · ${s.branch === "then" ? t("run.thenBranch") : t("run.elseBranch")}`}
                  </span>
                </div>
                <span className="run-step-time">{stepTime(s)}</span>
                {s.error && <p className="run-step-error">{s.error}</p>}
              </li>
            ))}
          </ol>
          <p className="run-note">{t("run.dataNote")}</p>
        </>
      )}
    </Shell>
  );
}
