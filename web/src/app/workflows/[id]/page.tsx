"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useParams } from "next/navigation";
import Nav from "../../../components/nav";
import QueryState from "../../../components/query-state";
import WorkflowEditor from "../../../components/workflow-editor";
import { call, useApi } from "../../../lib/api";
import { fromDocument } from "../../../lib/mvp-form";

// SCR-09, for the MVP: a saved workflow in the fixed form (UC-W4). One this form cannot show whole is read-only.
export default function EditWorkflow() {
  const api = useApi();
  const { id } = useParams<{ id: string }>();
  const workflow = useQuery({ queryKey: ["workflows", id], queryFn: () => call(api.GET("/workflows/{id}", { params: { path: { id } } })) });
  const w = workflow.data?.workflow;
  const form = w && fromDocument(w.definition);

  return (
    <main>
      <Nav />
      <h1>{w?.name ?? "Workflow"}</h1>
      <QueryState query={workflow} />
      {w && <Link href={`/workflows/${id}/runs`}>Runs</Link>}
      {w && (form ? <WorkflowEditor initial={form} view={w} /> : <p>This workflow was made outside this page and cannot be edited here. Switch it on or off, or delete it, from the workflows list.</p>)}
    </main>
  );
}
