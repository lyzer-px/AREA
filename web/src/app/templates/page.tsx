"use client";

import Shell from "../../components/shell";
import NotConnected from "../../components/not-connected";
import { useT } from "../../lib/lang";

// SCR-15. Templates: ready-made workflows to start from. The API does not describe them yet (3.6), so the list
// is not shown.
export default function Templates() {
  const { t } = useT();
  return (
    <Shell current="templates" title={t("templates.title")} subtitle={t("templates.subtitle")}>
      <NotConnected />
    </Shell>
  );
}
