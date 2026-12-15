"use client";

import Shell from "../../../components/shell";
import NotConnected from "../../../components/not-connected";
import { useT } from "../../../lib/lang";

// SCR-22. Admin: services. The admin routes are not in the API description yet (3.6), so the list is not shown.
export default function AdminServices() {
  const { t } = useT();
  return (
    <Shell current="adminServices" title={t("admin.services.title")} subtitle={t("admin.services.subtitle")}>
      <NotConnected />
    </Shell>
  );
}
