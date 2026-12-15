"use client";

import { useParams } from "next/navigation";
import NotConnected from "../../../../components/not-connected";
import Shell from "../../../../components/shell";
import { useT } from "../../../../lib/lang";

// SCR-21. Admin: one user and what an admin can do to them. The admin routes are not in the API description yet (3.6).
export default function AdminUser() {
  const { t } = useT();
  const { id } = useParams<{ id: string }>();
  return (
    <Shell
      current="users"
      title={id}
      crumbs={[{ label: t("admin.users.title"), href: "/admin/users" }, { label: id }]}
    >
      <NotConnected />
      <div className="actions-row">
        <button type="button" className="btn" disabled>
          {t("admin.user.sendReset")}
        </button>
        <button type="button" className="btn btn-danger-outline" disabled>
          {t("admin.user.ban")}
        </button>
      </div>
    </Shell>
  );
}
