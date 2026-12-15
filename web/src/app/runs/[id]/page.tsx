"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useParams } from "next/navigation";
import type { components } from "../../../api/schema";
import QueryState from "../../../components/query-state";
import Shell from "../../../components/shell";
import { RunOutcome } from "../../../components/status";
import { call, useApi } from "../../../lib/api";
import { useT } from "../../../lib/lang";

type Step = components["schemas"]["RunStepView"];

// SCR-11. Run (UC-W9): each node in the order it ended, never the data the nodes published.
// shortcut: Reload refetches; live steps (GET /runs/{id}/events, ADR 0009) come with the ProgressHub ticket.
export default function Run() {
  const api = useApi();
  const { t } = useT();
  const { id } = useParams<{ id: string }>();
  const run = useQuery({ queryKey: ["run", id], queryFn: () => call(api.GET("/runs/{id}", { params: { path: { id } } })) });
  const r = run.data?.run;
  const seconds = r?.finished_at ? Math.round((Date.parse(r.finished_at) - Date.parse(r.started_at)) / 1000) : null;
  const outcomeOf = (s: Step) => (s.outcome === "succeeded" ? t("run.stepSucceeded") : s.outcome === "failed" ? t("run.stepFailed") : t("run.stepNotRun"));
  const what = (s: Step) => (s.type === "condition" ? t("builder.if") : `${s.service} ${s.action ?? s.reaction}`);

  return (
    <Shell
      current="workflows"
      title={r ? `${t("run.title")} · ${r.workflow_name}` : t("run.title")}
      subtitle={r && t("run.triggered", { trigger: r.triggered_by, duration: seconds === null ? t("run.running") : t("runs.seconds", { seconds }) })}
      crumbs={[{ label: t("workflows.title"), href: "/workflows" }, { label: t("run.title") }]}
      actions={
        r && (
          <>
            <Link href={`/workflows/${r.workflow_id}/runs`} className="btn">
              {t("run.allRuns")}
            </Link>
            <button type="button" className="btn" onClick={() => run.refetch()} disabled={run.isFetching}>
              {t("run.reload")}
            </button>
          </>
        )
      }
    >
      <QueryState query={run} />
      {r && (
        <>
          <p>
            <RunOutcome outcome={r.outcome} />
            {r.stop_reason && <span className="muted"> {r.stop_reason}</span>}
          </p>
          <ol>
            {(r.steps ?? []).map((s) => (
              <li key={s.node} className="step">
                <strong>{s.node}</strong> · {what(s)} · {outcomeOf(s)}
                {s.branch && ` · ${s.branch === "then" ? t("run.thenBranch") : t("run.elseBranch")}`}
                {s.error && (
                  <span className="field-error">
                    {" "}
                    {s.error}
                  </span>
                )}
              </li>
            ))}
          </ol>
          <p className="field-hint">{t("run.dataNote")}</p>
        </>
      )}
    </Shell>
  );
}
