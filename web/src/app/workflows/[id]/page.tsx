"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useParams } from "next/navigation";
import QueryState from "../../../components/query-state";
import Shell from "../../../components/shell";
import WorkflowEditor from "../../../components/workflow-editor";
import { call, useApi } from "../../../lib/api";
import { useT } from "../../../lib/lang";
import { fromDocument } from "../../../lib/mvp-form";

// SCR-09, for the MVP: a saved workflow in the fixed form (UC-W4). One this form cannot show whole is read-only.
export default function EditWorkflow() {
  const api = useApi();
  const { t } = useT();
  const { id } = useParams<{ id: string }>();
  const workflow = useQuery({ queryKey: ["workflows", id], queryFn: () => call(api.GET("/workflows/{id}", { params: { path: { id } } })) });
  const w = workflow.data?.workflow;
  const form = w && fromDocument(w.definition);

  return (
    <Shell
      current="workflows"
      title={w?.name ?? t("workflows.title")}
      crumbs={[{ label: t("workflows.title"), href: "/workflows" }, { label: w?.name ?? t("workflows.title") }]}
      actions={
        w && (
          <Link href={`/workflows/${id}/runs`} className="btn">
            {t("workflows.history")}
          </Link>
        )
      }
    >
      <QueryState query={workflow} />
      {w &&
        (form ? (
          <WorkflowEditor initial={form} view={w} />
        ) : (
          <div className="banner banner-warn" role="note">
            <p>{t("builder.cannotEdit")}</p>
          </div>
        ))}
    </Shell>
  );
}
