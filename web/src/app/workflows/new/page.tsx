"use client";

import Link from "next/link";
import { useSyncExternalStore } from "react";
import Shell from "../../../components/shell";
import WorkflowEditor from "../../../components/workflow-editor";
import { useT } from "../../../lib/lang";
import { emptyForm } from "../../../lib/mvp-form";

const browserZone = () => Intl.DateTimeFormat().resolvedOptions().timeZone;

// SCR-09, for the MVP: a new workflow in the fixed form, in the browser's time zone.
export default function NewWorkflow() {
  const { t } = useT();
  // The zone is the browser's: none while the page renders on the server.
  const zone = useSyncExternalStore(
    () => () => {},
    browserZone,
    () => "",
  );
  return (
    <Shell current="workflows" title={t("builder.new")} crumbs={[{ label: t("workflows.title"), href: "/workflows" }, { label: t("builder.new") }]}>
      {zone ? <WorkflowEditor initial={emptyForm(zone)} /> : <p role="status">{t("common.loading")}</p>}
      <p className="muted">
        <Link href="/workflows">{t("common.back")}</Link>
      </p>
    </Shell>
  );
}
