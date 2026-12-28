"use client";

import Link from "next/link";
import AuthLayout from "../components/auth-layout";
import CrashedRocket from "../components/crashed-rocket";
import { SearchIcon } from "../components/icons";
import { useT } from "../lib/lang";

// SCR-23. Page not found: says so, and offers the way back.
export default function NotFound() {
  const { t } = useT();
  return (
    <AuthLayout>
      <CrashedRocket />
      <section className="err-card tone-neutral">
        <span className="err-icon">
          <SearchIcon />
        </span>
        <h1>{t("errors.notFoundTitle")}</h1>
        <p>{t("errors.notFoundText")}</p>
        <Link href="/workflows" className="btn btn-primary">
          {t("errors.goWorkflows")}
        </Link>
      </section>
    </AuthLayout>
  );
}
