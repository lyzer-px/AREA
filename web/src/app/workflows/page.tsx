"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useState } from "react";
import ConfirmDialog from "../../components/confirm-dialog";
import Nav from "../../components/nav";
import OnSwitch from "../../components/on-switch";
import QueryState from "../../components/query-state";
import RunNow from "../../components/run-now";
import { call, errorCode, signedOut, useApi } from "../../lib/api";
import { message } from "../../lib/messages";

// SCR-08. Workflows (UC-W5): each workflow, its status, on or off, and what can be done with it.
// Loading the list also checks the session: a 401 goes to /sign-in (app/providers.tsx).
export default function Workflows() {
  const api = useApi();
  const queryClient = useQueryClient();
  const workflows = useQuery({ queryKey: ["workflows"], queryFn: () => call(api.GET("/workflows")) });
  const [deleting, setDeleting] = useState<{ id: string; name: string } | null>(null);
  const remove = useMutation({
    mutationFn: (id: string) => call(api.DELETE("/workflows/{id}", { params: { path: { id } } })),
    onSettled: () => queryClient.invalidateQueries({ queryKey: ["workflows"] }),
  });
  const list = workflows.data?.workflows ?? [];

  return (
    <main>
      <Nav />
      <h1>Workflows</h1>
      <p>
        <Link href="/workflows/new">New workflow</Link>
      </p>
      <QueryState query={workflows} />
      {remove.isError && !signedOut(remove.error) && <p role="alert">{message(errorCode(remove.error))}</p>}
      {workflows.isSuccess && list.length === 0 && <p>No workflow yet.</p>}
      {list.length > 0 && (
        <table>
          <thead>
            <tr>
              <th>Name</th>
              <th>Status</th>
              <th>On</th>
              <th>Actions</th>
            </tr>
          </thead>
          <tbody>
            {list.map((w) => (
              <tr key={w.id}>
                <td>{w.name}</td>
                <td>{w.status}</td>
                <td>
                  <OnSwitch workflow={w} />
                </td>
                <td>
                  <RunNow workflow={w} /> · <Link href={`/workflows/${w.id}`}>Edit</Link> · <Link href={`/workflows/${w.id}/runs`}>Runs</Link> ·{" "}
                  <button type="button" onClick={() => setDeleting(w)}>
                    Delete
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {deleting && (
        <ConfirmDialog
          title={`Delete “${deleting.name}”?`}
          confirm="Delete"
          onCancel={() => setDeleting(null)}
          onConfirm={() => {
            remove.mutate(deleting.id);
            setDeleting(null);
          }}
        >
          <p>The workflow is deleted for good. Its run records are kept.</p>
        </ConfirmDialog>
      )}
    </main>
  );
}
