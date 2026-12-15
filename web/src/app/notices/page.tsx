"use client";

import Shell from "../../components/shell";
import NotConnected from "../../components/not-connected";
import { useT } from "../../lib/lang";

// SCR-12. Notices: what needs the user's attention, such as a service to reconnect. The API does not describe
// them yet (3.6), so the list is not shown.
export default function Notices() {
  const { t } = useT();
  return (
    <Shell current="notices" title={t("notices.title")} subtitle={t("notices.note")}>
      <NotConnected />
    </Shell>
  );
}
