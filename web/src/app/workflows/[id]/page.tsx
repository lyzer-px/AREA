"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useParams } from "next/navigation";
import Builder from "../../../components/builder";
import QueryState from "../../../components/query-state";
import Shell from "../../../components/shell";
import { call, useApi } from "../../../lib/api";
import { fromGraph } from "../../../lib/builder";
import { useT } from "../../../lib/lang";

// SCR-09. A saved workflow (UC-W4). One the builder cannot draw whole is read-only.
export default function EditWorkflow() {
  const api = useApi();
  const { t } = useT();
  const { id } = useParams<{ id: string }>();
  const workflow = useQuery({ queryKey: ["workflows", id], queryFn: () => call(api.GET("/workflows/{id}", { params: { path: { id } } })) });
  const w = workflow.data?.workflow;
  const model = w && fromGraph(w.definition);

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
        (model ? (
          <Builder key={w.id} initial={model} view={w} />
        ) : (
          <div className="banner banner-warn" role="note">
            <p>{t("builder.cannotEdit")}</p>
          </div>
        ))}
    </Shell>
  );
}
