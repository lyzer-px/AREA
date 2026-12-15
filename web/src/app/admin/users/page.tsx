"use client";

import Shell from "../../../components/shell";
import NotConnected from "../../../components/not-connected";
import { useT } from "../../../lib/lang";

// SCR-19. Admin: users. The admin routes are not in the API description yet (3.6), so the list is not shown.
export default function Users() {
  const { t } = useT();
  return (
    <Shell current="users" title={t("admin.users.title")} subtitle={t("admin.area")}>
      <NotConnected />
      <div className="field">
        <label htmlFor="user-search">{t("admin.users.search")}</label>
        <input id="user-search" type="search" disabled />
      </div>
    </Shell>
  );
}
