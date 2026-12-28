"use client";

import { useMutation } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { call, errorCode, signedOut, useApi } from "../lib/api";
import { useT } from "../lib/lang";
import { message } from "../lib/messages";

// RunNow starts a run of the saved workflow by hand, on or off, then opens it (UC-W11). Only a complete workflow
// can run: OnSwitch shows why another cannot.
export default function RunNow({ workflow }: { workflow: { id: string; status: string } }) {
  const api = useApi();
  const router = useRouter();
  const { t } = useT();
  const run = useMutation({
    mutationFn: () => call(api.POST("/workflows/{id}/run", { params: { path: { id: workflow.id } } })),
    onSuccess: ({ run_id }) => router.push(`/runs/${run_id}`),
  });
  return (
    <span>
      <button type="button" className="btn btn-small" onClick={() => run.mutate()} disabled={workflow.status !== "complete" || run.isPending}>
        {run.isPending ? t("workflows.runStarting") : t("workflows.runNow")}
      </button>
      {run.isError && !signedOut(run.error) && (
        <span role="alert" className="field-error">
          {" "}
          {message(t, errorCode(run.error))}
        </span>
      )}
    </span>
  );
}
