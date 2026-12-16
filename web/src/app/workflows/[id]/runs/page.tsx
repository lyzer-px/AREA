"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useParams, useSearchParams } from "next/navigation";
import QueryState from "../../../../components/query-state";
import Shell from "../../../../components/shell";
import { RunOutcome } from "../../../../components/status";
import { call, useApi } from "../../../../lib/api";
import { useT } from "../../../../lib/lang";
import { when } from "../../../../lib/when";

// SCR-10. Run history (UC-W8): 20 runs a page, most recent first. It works for a deleted workflow too (RG26):
// its name is then unknown, and the history shows without it.
export default function RunHistory() {
  const api = useApi();
  const { t, lang } = useT();
  const { id } = useParams<{ id: string }>();
  const page = Math.max(
    1,
    Math.trunc(Number(useSearchParams().get("page"))) || 1,
  );
  const runs = useQuery({
    queryKey: ["runs", id, page],
    queryFn: () =>
      call(
        api.GET("/workflows/{id}/runs", {
          params: { path: { id }, query: { page } },
        }),
      ),
  });
  const name = useQuery({
    queryKey: ["workflows", id],
    queryFn: () =>
      call(api.GET("/workflows/{id}", { params: { path: { id } } })),
    retry: false,
  }).data?.workflow.name;
  const list = runs.data?.runs ?? [];
  const next = runs.data?.next_page;

  return (
    <Shell
      current="workflows"
      title={t("runs.title")}
      subtitle={name ? t("runs.subtitle", { name }) : undefined}
      crumbs={[
        { label: t("workflows.title"), href: "/workflows" },
        ...(name ? [{ label: name, href: `/workflows/${id}` }] : []),
        { label: t("runs.title") },
      ]}
    >
      <QueryState query={runs} />
      {runs.isSuccess && list.length === 0 && (
        <p className="card">
          {page === 1 ? t("runs.empty") : t("runs.emptyPage")}
        </p>
      )}
      {list.length > 0 && (
        <div className="table-wrap rh-table">
          <table>
            <thead>
              <tr>
                <th scope="col">{t("runs.colWhen")}</th>
                <th scope="col">{t("runs.colTrigger")}</th>
                <th scope="col">{t("runs.colOutcome")}</th>
                <th scope="col">
                  <span className="visually-hidden">{t("runs.open")}</span>
                </th>
              </tr>
            </thead>
            <tbody>
              {list.map((r) => (
                <tr key={r.id}>
                  <td className="rh-when">{when(t, lang, r.started_at)}</td>
                  <td>{r.triggered_by}</td>
                  <td>
                    <RunOutcome outcome={r.outcome} />
                  </td>
                  <td>
                    <Link
                      href={`/runs/${r.id}`}
                      aria-label={`${t("runs.open")}: ${when(t, lang, r.started_at)}`}
                    >
                      {t("runs.open")}
                    </Link>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {(page > 1 || next != null) && (
        <nav aria-label={t("runs.title")} className="pager rh-pager">
          {page > 1 ? (
            <Link
              className="btn"
              href={`/workflows/${id}/runs?page=${page - 1}`}
            >
              {t("common.previous")}
            </Link>
          ) : (
            <span className="btn" aria-disabled="true">
              {t("common.previous")}
            </span>
          )}
          <span className="muted">{t("runs.page", { page })}</span>
          {next != null ? (
            <Link className="btn" href={`/workflows/${id}/runs?page=${next}`}>
              {t("common.next")}
            </Link>
          ) : (
            <span className="btn" aria-disabled="true">
              {t("common.next")}
            </span>
          )}
        </nav>
      )}
    </Shell>
  );
}
