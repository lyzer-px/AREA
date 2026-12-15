"use client";

import Shell from "../../../components/shell";
import NotConnected from "../../../components/not-connected";
import { useT } from "../../../lib/lang";

// SCR-18. Import a workflow from its JSON document. The route is not in the API description yet (3.6): the
// form is shown, and cannot be sent.
export default function Import() {
  const { t } = useT();
  return (
    <Shell current="workflows" title={t("import.title")} subtitle={t("import.intro")} crumbs={[{ label: t("workflows.title"), href: "/workflows" }, { label: t("import.title") }]}>
      <NotConnected />
      <form className="card" onSubmit={(e) => e.preventDefault()}>
        <div className="field">
          <label htmlFor="workflow-json">{t("import.label")}</label>
          <textarea id="workflow-json" name="json" rows={12} className="mono" disabled />
        </div>
        <button type="submit" className="btn btn-primary" disabled>
          {t("import.submit")}
        </button>
      </form>
      <details className="card">
        <summary>{t("import.formatTitle")}</summary>
        <p>{t("import.formatText")}</p>
      </details>
    </Shell>
  );
}
