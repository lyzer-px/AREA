"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useParams } from "next/navigation";
import Builder, { BuilderFrame } from "../../../components/builder";
import { AlertIcon } from "../../../components/icons";
import { call, errorCode, signedOut, useApi } from "../../../lib/api";
import { fromGraph } from "../../../lib/builder";
import { useT } from "../../../lib/lang";
import { message } from "../../../lib/messages";

// SCR-09. A saved workflow (UC-W4): loading, then the builder, or the failure with a retry. One the builder cannot
// draw whole is read-only.
export default function EditWorkflow() {
  const api = useApi();
  const { t } = useT();
  const { id } = useParams<{ id: string }>();
  const workflow = useQuery({ queryKey: ["workflows", id], queryFn: () => call(api.GET("/workflows/{id}", { params: { path: { id } } })) });
  const w = workflow.data?.workflow;
  const model = w && fromGraph(w.definition);

  return (
    <div className="editor-window">
      {workflow.isPending && (
        <BuilderFrame>
          <div className="canvas-loading" aria-busy="true">
            <div className="canvas-skeleton" aria-hidden="true">
              <span />
              <span />
              <span />
            </div>
            <p role="status">{t("builder.loading")}</p>
          </div>
        </BuilderFrame>
      )}
      {workflow.isError && !signedOut(workflow.error) && (
        <BuilderFrame>
          <div className="canvas-failed" role="alert">
            <span className="canvas-failed-icon">
              <AlertIcon />
            </span>
            <h2>{t("builder.loadFailed")}</h2>
            {/* The server said why (not found...); with no answer, it is the connection. */}
            <p>{errorCode(workflow.error) ? message(t, errorCode(workflow.error)) : t("builder.loadFailedHint")}</p>
            <div>
              <button type="button" className="btn btn-primary" onClick={() => workflow.refetch()}>
                {t("builder.retry")}
              </button>
              <Link href="/workflows">{t("builder.backToWorkflows")}</Link>
            </div>
          </div>
        </BuilderFrame>
      )}
      {w &&
        (model ? (
          <Builder key={w.id} initial={model} view={w} />
        ) : (
          <div className="banner banner-warn" role="note">
            <p>{t("builder.cannotEdit")}</p>
          </div>
        ))}
    </div>
  );
}
