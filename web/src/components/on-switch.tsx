"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useId } from "react";
import type { components } from "../api/schema";
import { call, errorCode, signedOut, useApi } from "../lib/api";
import { useT } from "../lib/lang";
import { message, type Translate } from "../lib/messages";

type Workflow = Pick<components["schemas"]["WorkflowView"], "id" | "status" | "enabled" | "missing">;

// offReason says why a workflow cannot be switched on, or null when it can (UC-W6).
export function offReason(t: Translate, w: Workflow): string | null {
  if (w.status === "complete") return null;
  if (w.status === "invalid") return t("workflows.reasonValid");
  const service = w.missing?.find((m) => m.service)?.service;
  return service ? t("workflows.reasonService", { service: service[0].toUpperCase() + service.slice(1) }) : t("workflows.reasonFields");
}

// OnSwitch switches a workflow on or off (UC-W6). It is locked, with the reason, until the workflow is complete;
// one already on can always be switched off. showState labels it On or Off, as the builder's header does.
export default function OnSwitch({
  workflow,
  onToggled,
  showState,
}: {
  workflow: Workflow;
  onToggled?: (w: components["schemas"]["WorkflowView"]) => void;
  showState?: boolean;
}) {
  const api = useApi();
  const { t } = useT();
  const queryClient = useQueryClient();
  const id = useId();
  const toggle = useMutation({
    mutationFn: (on: boolean) => call(api.POST(on ? "/workflows/{id}/enable" : "/workflows/{id}/disable", { params: { path: { id: workflow.id } } })),
    onSuccess: ({ workflow }) => {
      onToggled?.(workflow);
      return queryClient.invalidateQueries({ queryKey: ["workflows"] });
    },
  });
  const reason = workflow.enabled ? null : offReason(t, workflow);
  const failed = toggle.isError && !signedOut(toggle.error);
  return (
    <span>
      <label className="switch">
        <input
          type="checkbox"
          checked={workflow.enabled}
          disabled={reason !== null || toggle.isPending}
          aria-describedby={reason ? `${id}-reason` : failed ? `${id}-error` : undefined}
          onChange={(e) => toggle.mutate(e.target.checked)}
        />
        <span>{t(showState && !workflow.enabled ? "status.off" : "status.on")}</span>
      </label>
      {reason && (
        <small id={`${id}-reason`} className="field-hint">
          {reason}
        </small>
      )}
      {failed && (
        <span id={`${id}-error`} role="alert" className="field-error">
          {message(t, errorCode(toggle.error))}
        </span>
      )}
    </span>
  );
}
