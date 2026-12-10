"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useId } from "react";
import type { components } from "../api/schema";
import { call, errorCode, signedOut, useApi } from "../lib/api";
import { message } from "../lib/messages";

type Workflow = Pick<components["schemas"]["WorkflowView"], "id" | "status" | "enabled" | "missing">;

// offReason says why a workflow cannot be switched on, or null when it can (UC-W6).
export function offReason(w: Workflow): string | null {
  if (w.status === "complete") return null;
  if (w.status === "invalid") return "Not valid: fix its errors first";
  const service = w.missing?.find((m) => m.service)?.service;
  return service ? `Not complete: ${service[0].toUpperCase()}${service.slice(1)} is not connected` : "Not complete: some fields are empty";
}

// OnSwitch switches a workflow on or off (UC-W6). It is locked, with the reason, until the workflow is complete;
// one already on can always be switched off.
export default function OnSwitch({ workflow, onToggled }: { workflow: Workflow; onToggled?: (w: components["schemas"]["WorkflowView"]) => void }) {
  const api = useApi();
  const queryClient = useQueryClient();
  const id = useId();
  const toggle = useMutation({
    mutationFn: (on: boolean) => call(api.POST(on ? "/workflows/{id}/enable" : "/workflows/{id}/disable", { params: { path: { id: workflow.id } } })),
    onSuccess: ({ workflow }) => {
      onToggled?.(workflow);
      return queryClient.invalidateQueries({ queryKey: ["workflows"] });
    },
  });
  const reason = workflow.enabled ? null : offReason(workflow);
  const failed = toggle.isError && !signedOut(toggle.error);
  return (
    <span>
      <label>
        <input
          type="checkbox"
          checked={workflow.enabled}
          disabled={reason !== null || toggle.isPending}
          aria-describedby={reason ? `${id}-reason` : failed ? `${id}-error` : undefined}
          onChange={(e) => toggle.mutate(e.target.checked)}
        />{" "}
        On
      </label>
      {reason && <small id={`${id}-reason`}> {reason}</small>}
      {failed && (
        <span id={`${id}-error`} role="alert">
          {" "}
          {message(errorCode(toggle.error))}
        </span>
      )}
    </span>
  );
}
