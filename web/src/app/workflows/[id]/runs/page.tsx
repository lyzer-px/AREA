"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useParams, useSearchParams } from "next/navigation";
import Nav from "../../../../components/nav";
import QueryState from "../../../../components/query-state";
import { call, useApi } from "../../../../lib/api";

// SCR-10. Run history (UC-W8): 20 runs a page, most recent first. It works for a deleted workflow too (RG26).
export default function RunHistory() {
  const api = useApi();
  const { id } = useParams<{ id: string }>();
  const page = Math.max(1, Math.trunc(Number(useSearchParams().get("page"))) || 1);
  const runs = useQuery({
    queryKey: ["runs", id, page],
    queryFn: () => call(api.GET("/workflows/{id}/runs", { params: { path: { id }, query: { page } } })),
  });
  const list = runs.data?.runs ?? [];
  const next = runs.data?.next_page;

  return (
    <main>
      <Nav />
      <h1>Runs</h1>
      <p>
        <Link href={`/workflows/${id}`}>The workflow</Link>
      </p>
      <QueryState query={runs} />
      {runs.isSuccess && list.length === 0 && <p>{page === 1 ? "This workflow has not run yet." : "No run on this page."}</p>}
      {list.length > 0 && (
        <table>
          <thead>
            <tr>
              <th>Started</th>
              <th>Triggered by</th>
              <th>Outcome</th>
            </tr>
          </thead>
          <tbody>
            {list.map((r) => (
              <tr key={r.id}>
                <td>
                  <Link href={`/runs/${r.id}`}>{new Date(r.started_at).toLocaleString()}</Link>
                </td>
                <td>{r.triggered_by}</td>
                <td>{r.outcome}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      <nav aria-label="Pages">
        {page > 1 && <Link href={`/workflows/${id}/runs?page=${page - 1}`}>Previous page</Link>} {next != null && <Link href={`/workflows/${id}/runs?page=${next}`}>Next page</Link>}
      </nav>
    </main>
  );
}
