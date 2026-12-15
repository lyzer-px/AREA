"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useParams, useSearchParams } from "next/navigation";
import QueryState from "../../../../components/query-state";
import Shell from "../../../../components/shell";
import { RunOutcome } from "../../../../components/status";
import { call, useApi } from "../../../../lib/api";
import { useT } from "../../../../lib/lang";

// SCR-10. Run history (UC-W8): 20 runs a page, most recent first. It works for a deleted workflow too (RG26).
export default function RunHistory() {
  const api = useApi();
  const { t } = useT();
  const { id } = useParams<{ id: string }>();
  const page = Math.max(1, Math.trunc(Number(useSearchParams().get("page"))) || 1);
  const runs = useQuery({
    queryKey: ["runs", id, page],
    queryFn: () => call(api.GET("/workflows/{id}/runs", { params: { path: { id }, query: { page } } })),
  });
  const list = runs.data?.runs ?? [];
  const next = runs.data?.next_page;

  return (
    <Shell
      current="workflows"
      title={t("runs.title")}
      crumbs={[{ label: t("workflows.title"), href: "/workflows" }, { label: t("runs.title") }]}
    >
      <QueryState query={runs} />
      {runs.isSuccess && list.length === 0 && <p className="card">{page === 1 ? t("runs.empty") : t("runs.emptyPage")}</p>}
      {list.length > 0 && (
        <div className="table-wrap">
          <table>
            <thead>
              <tr>
                <th scope="col">{t("runs.colWhen")}</th>
                <th scope="col">{t("runs.colTrigger")}</th>
                <th scope="col">{t("runs.colOutcome")}</th>
              </tr>
            </thead>
            <tbody>
              {list.map((r) => (
                <tr key={r.id}>
                  <td>
                    <Link href={`/runs/${r.id}`}>{new Date(r.started_at).toLocaleString()}</Link>
                  </td>
                  <td>{r.triggered_by}</td>
                  <td>
                    <RunOutcome outcome={r.outcome} />
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      <nav aria-label={t("runs.title")} className="pager">
        {page > 1 && <Link href={`/workflows/${id}/runs?page=${page - 1}`}>{t("common.previous")}</Link>}
        {next != null && <Link href={`/workflows/${id}/runs?page=${next}`}>{t("common.next")}</Link>}
      </nav>
    </Shell>
  );
}
