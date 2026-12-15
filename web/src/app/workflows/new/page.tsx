"use client";

import Builder from "../../../components/builder";
import Shell from "../../../components/shell";
import { emptyModel } from "../../../lib/builder";
import { useT } from "../../../lib/lang";

// SCR-09. A new workflow: the canvas asks for the trigger first.
export default function NewWorkflow() {
  const { t } = useT();
  return (
    <Shell current="workflows" title={t("builder.new")} crumbs={[{ label: t("workflows.title"), href: "/workflows" }, { label: t("builder.new") }]}>
      <Builder initial={emptyModel()} />
    </Shell>
  );
}
