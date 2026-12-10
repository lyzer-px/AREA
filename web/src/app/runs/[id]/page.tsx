"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useParams } from "next/navigation";
import type { components } from "../../../api/schema";
import Nav from "../../../components/nav";
import QueryState from "../../../components/query-state";
import { call, useApi } from "../../../lib/api";

type Step = components["schemas"]["RunStepView"];

// What a step did: the condition, or the service and its Action or REAction.
const what = (s: Step) => (s.type === "condition" ? "condition" : `${s.service} ${s.action ?? s.reaction}`);

// SCR-11. Run (UC-W9): each node in the order it ended, never the data the nodes published.
// shortcut: Reload refetches; live steps (GET /runs/{id}/events, ADR 0009) come with the ProgressHub ticket.
export default function Run() {
  const api = useApi();
  const { id } = useParams<{ id: string }>();
  const run = useQuery({ queryKey: ["run", id], queryFn: () => call(api.GET("/runs/{id}", { params: { path: { id } } })) });
  const r = run.data?.run;

  return (
    <main>
      <Nav />
      <h1>{r ? `Run of ${r.workflow_name}` : "Run"}</h1>
      <QueryState query={run} />
      {r && (
        <>
          <p>
            <Link href={`/workflows/${r.workflow_id}/runs`}>All runs of this workflow</Link>
          </p>
          <p>
            Outcome: {r.outcome}
            {r.stop_reason && ` (${r.stop_reason})`}. Started {new Date(r.started_at).toLocaleString()}
            {r.finished_at && `, finished ${new Date(r.finished_at).toLocaleString()}`}.{" "}
            <button type="button" onClick={() => run.refetch()} disabled={run.isFetching}>
              Reload
            </button>
          </p>
          <ol>
            {(r.steps ?? []).map((s) => (
              <li key={s.node}>
                {s.node} ({what(s)}): {s.outcome.replace("_", " ")}
                {s.branch && `, took the ${s.branch} branch`}
                {s.error && `. Error: ${s.error}`}
              </li>
            ))}
          </ol>
        </>
      )}
    </main>
  );
}
