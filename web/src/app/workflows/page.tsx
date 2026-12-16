"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useState } from "react";
import ConfirmDialog from "../../components/confirm-dialog";
import OnSwitch from "../../components/on-switch";
import QueryState from "../../components/query-state";
import RunNow from "../../components/run-now";
import Shell from "../../components/shell";
import { WarnIcon } from "../../components/icons";
import { WorkflowStatus } from "../../components/status";
import type { components } from "../../api/schema";
import { call, errorCode, signedOut, useApi } from "../../lib/api";
import { useT } from "../../lib/lang";
import { message } from "../../lib/messages";
import { when } from "../../lib/when";

type Summary = components["schemas"]["WorkflowSummary"];
type Services = components["schemas"]["ServiceSummary"][];

const outcomeSymbol = {
  running: "●",
  succeeded: "✓",
  partial: "◖",
  failed: "✕",
  stopped: "■",
} as const;

// LastRun shows the outcome and time of the workflow's latest run, from the first page of its history (UC-W8).
function LastRun({ id }: { id: string }) {
  const api = useApi();
  const { t, lang } = useT();
  const runs = useQuery({
    queryKey: ["runs", id, 1],
    queryFn: () =>
      call(
        api.GET("/workflows/{id}/runs", {
          params: { path: { id }, query: { page: 1 } },
        }),
      ),
  });
  if (!runs.isSuccess) return <span className="wf-sub">—</span>;
  const last = runs.data.runs?.[0];
  if (!last)
    return (
      <>
        <span className="wf-run">{t("workflows.neverRun")}</span>
        <span className="wf-sub">—</span>
      </>
    );
  return (
    <>
      <span className={`wf-run wf-run-${last.outcome}`}>
        <span aria-hidden="true">{outcomeSymbol[last.outcome]}</span>{" "}
        {t(`status.${last.outcome}`)}
      </span>
      <span className="wf-sub">{when(t, lang, last.started_at)}</span>
    </>
  );
}

// The trigger as people read it: "Gmail · New mail", from the catalogue; its ID while the catalogue loads.
function triggerLabel(services: Services | undefined, trigger: string) {
  const [service, op] = trigger.split(".");
  const s = services?.find((x) => x.id === service);
  const a = s?.actions?.find((x) => x.id === op);
  return s && a ? `${s.name} · ${a.name}` : trigger;
}

const serviceName = (services: Services | undefined, id: string) =>
  services?.find((s) => s.id === id)?.name ?? id;

// SCR-08. Workflows (UC-W5): each workflow, its status, on or off, and what can be done with it.
// Loading the list also checks the session: a 401 goes to /sign-in (app/providers.tsx).
export default function Workflows() {
  const api = useApi();
  const { t } = useT();
  const queryClient = useQueryClient();
  const workflows = useQuery({
    queryKey: ["workflows"],
    queryFn: () => call(api.GET("/workflows")),
  });
  const [deleting, setDeleting] = useState<{ id: string; name: string } | null>(
    null,
  );
  const remove = useMutation({
    mutationFn: (id: string) =>
      call(api.DELETE("/workflows/{id}", { params: { path: { id } } })),
    onSettled: () => queryClient.invalidateQueries({ queryKey: ["workflows"] }),
  });
  const services =
    useQuery({
      queryKey: ["services"],
      queryFn: () => call(api.GET("/services")),
    }).data?.services ?? undefined;
  const list = workflows.data?.workflows ?? [];
  const on = list.filter((w) => w.enabled).length;
  const reconnect = (w: Summary) =>
    w.notices?.find((n) => n.kind === "reconnect" && n.service)?.service;
  // One banner a service to reconnect, naming the workflows it pauses.
  const lost = [
    ...new Set(list.map(reconnect).filter((s): s is string => !!s)),
  ].map((id) => ({
    id,
    name: serviceName(services, id),
    paused: list.filter((w) => reconnect(w) === id).map((w) => w.name),
  }));

  return (
    <Shell
      current="workflows"
      title={t("workflows.title")}
      subtitle={
        workflows.isSuccess
          ? t("workflows.summary", { total: list.length, on })
          : undefined
      }
      actions={
        <>
          <Link href="/workflows/import" className="btn">
            {t("workflows.import")}
          </Link>
          <Link href="/workflows/new" className="btn btn-primary">
            {t("workflows.new")}
          </Link>
        </>
      }
    >
      <QueryState query={workflows} />
      {remove.isError && !signedOut(remove.error) && (
        <p role="alert" className="banner banner-danger">
          {message(t, errorCode(remove.error))}
        </p>
      )}
      {lost.map((l) => (
        <p key={l.id} className="wf-banner">
          <WarnIcon />
          <span>
            {t("workflows.lost", { service: l.name })}{" "}
            <strong>{l.paused.join(", ")}</strong>{" "}
            {t(
              l.paused.length === 1
                ? "workflows.pausedOne"
                : "workflows.pausedMany",
            )}
          </span>
          <Link href={`/services/${l.id}`}>
            {t("workflows.reconnect", { service: l.name })}
          </Link>
        </p>
      ))}
      {workflows.isSuccess && list.length === 0 && (
        <div className="empty card">
          <p>
            <strong>{t("workflows.empty")}</strong>
          </p>
          <p className="muted">{t("workflows.emptyHint")}</p>
          <Link href="/templates" className="btn">
            {t("workflows.browseTemplates")}
          </Link>
        </div>
      )}
      {list.length > 0 && (
        <div className="table-wrap wf-table">
          <table>
            <thead>
              <tr>
                <th scope="col">{t("workflows.colName")}</th>
                <th scope="col">{t("workflows.colTrigger")}</th>
                <th scope="col">{t("workflows.colStatus")}</th>
                <th scope="col">{t("workflows.colLastRun")}</th>
                <th scope="col">{t("workflows.colOn")}</th>
                <th scope="col">
                  <span className="visually-hidden">
                    {t("workflows.colActions")}
                  </span>
                </th>
              </tr>
            </thead>
            <tbody>
              {list.map((w) => (
                <tr key={w.id}>
                  <td>
                    <span className="wf-name">{w.name}</span>
                    {reconnect(w) ? (
                      <span className="wf-sub wf-sub-warn">
                        {t("workflows.pausedReconnect", {
                          service: serviceName(services, reconnect(w)!),
                        })}
                      </span>
                    ) : w.status === "draft" && w.missing?.length ? (
                      <span className="wf-sub">
                        {t(
                          w.missing.length === 1
                            ? "workflows.missingCount"
                            : "workflows.missingCountMany",
                          { count: w.missing.length },
                        )}
                      </span>
                    ) : null}
                  </td>
                  <td>{w.trigger ? triggerLabel(services, w.trigger) : "—"}</td>
                  <td>
                    <WorkflowStatus status={w.status} />
                  </td>
                  <td>
                    <LastRun id={w.id} />
                  </td>
                  <td>
                    <OnSwitch workflow={w} />
                  </td>
                  <td>
                    <details className="wf-menu">
                      <summary className="btn" aria-label={t("workflows.more")}>
                        <span aria-hidden="true">···</span>
                      </summary>
                      <div className="wf-menu-list">
                        <RunNow workflow={w} />
                        <Link href={`/workflows/${w.id}`}>
                          {t("workflows.edit")}
                        </Link>
                        <Link href={`/workflows/${w.id}/runs`}>
                          {t("workflows.history")}
                        </Link>
                        <button
                          type="button"
                          className="wf-menu-danger"
                          onClick={() => setDeleting(w)}
                        >
                          {t("common.delete")}
                        </button>
                      </div>
                    </details>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {deleting && (
        <ConfirmDialog
          title={t("workflows.deleteTitle", { name: deleting.name })}
          confirm={t("common.delete")}
          danger
          onCancel={() => setDeleting(null)}
          onConfirm={() => {
            remove.mutate(deleting.id);
            setDeleting(null);
          }}
        >
          <p>{t("workflows.deleteBody")}</p>
        </ConfirmDialog>
      )}
    </Shell>
  );
}
