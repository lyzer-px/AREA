"use client";

import Link from "next/link";
import AuthLayout from "../components/auth-layout";
import { useT } from "../lib/lang";

// SCR-23. Page not found: says so, and offers the way back.
export default function NotFound() {
  const { t } = useT();
  return (
    <AuthLayout>
      <h1>{t("errors.notFoundTitle")}</h1>
      <p>{t("errors.notFoundText")}</p>
      <p>
        <Link href="/workflows">{t("errors.goWorkflows")}</Link>
      </p>
    </AuthLayout>
  );
}
