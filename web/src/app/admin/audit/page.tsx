"use client";

import Shell from "../../../components/shell";
import NotConnected from "../../../components/not-connected";
import { useT } from "../../../lib/lang";

// Admin: the audit log. The admin routes are not in the API description yet (3.6), so no entry is shown.
// SCR-22. Admin: the audit log. The admin routes are not in the API description yet (3.6), so the log is not shown.
export default function AuditLog() {
  const { t } = useT();
  return (
    <Shell current="audit" title={t("admin.audit.title")} subtitle={t("admin.audit.subtitle")}>
      <NotConnected />
      <p className="muted">{t("admin.audit.empty")}</p>
    </Shell>
  );
}
