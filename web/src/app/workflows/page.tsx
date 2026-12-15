"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useState } from "react";
import ConfirmDialog from "../../components/confirm-dialog";
import OnSwitch from "../../components/on-switch";
import QueryState from "../../components/query-state";
import RunNow from "../../components/run-now";
import Shell from "../../components/shell";
import { WorkflowStatus } from "../../components/status";
import { call, errorCode, signedOut, useApi } from "../../lib/api";
import { useT } from "../../lib/lang";
import { message } from "../../lib/messages";

// SCR-08. Workflows (UC-W5): each workflow, its status, on or off, and what can be done with it.
// Loading the list also checks the session: a 401 goes to /sign-in (app/providers.tsx).
export default function Workflows() {
  const api = useApi();
  const { t } = useT();
  const queryClient = useQueryClient();
  const workflows = useQuery({ queryKey: ["workflows"], queryFn: () => call(api.GET("/workflows")) });
  const [deleting, setDeleting] = useState<{ id: string; name: string } | null>(null);
  const remove = useMutation({
    mutationFn: (id: string) => call(api.DELETE("/workflows/{id}", { params: { path: { id } } })),
    onSettled: () => queryClient.invalidateQueries({ queryKey: ["workflows"] }),
  });
  const list = workflows.data?.workflows ?? [];
  const on = list.filter((w) => w.enabled).length;

  return (
    <Shell
      current="workflows"
      title={t("workflows.title")}
      subtitle={workflows.isSuccess ? t("workflows.summary", { total: list.length, on }) : undefined}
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
        <div className="table-wrap">
          <table>
            <thead>
              <tr>
                <th scope="col">{t("workflows.colName")}</th>
                <th scope="col">{t("workflows.colTrigger")}</th>
                <th scope="col">{t("workflows.colStatus")}</th>
                <th scope="col">{t("workflows.colLastRun")}</th>
                <th scope="col">{t("workflows.colOn")}</th>
                <th scope="col">{t("workflows.colActions")}</th>
              </tr>
            </thead>
            <tbody>
              {list.map((w) => (
                <tr key={w.id}>
                  <td>{w.name}</td>
                  <td className="mono">{w.trigger || "—"}</td>
                  <td>
                    <WorkflowStatus status={w.status} />
                  </td>
                  <td>—</td>
                  <td>
                    <OnSwitch workflow={w} />
                  </td>
                  <td>
                    <div className="actions-row">
                      <RunNow workflow={w} />
                      <Link href={`/workflows/${w.id}`}>{t("workflows.edit")}</Link>
                      <Link href={`/workflows/${w.id}/runs`}>{t("workflows.history")}</Link>
                      <button type="button" className="btn btn-danger-outline btn-small" onClick={() => setDeleting(w)}>
                        {t("common.delete")}
                      </button>
                    </div>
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
