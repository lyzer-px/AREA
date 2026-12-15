"use client";

import { useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import type { ReactNode } from "react";
import type { components } from "../api/schema";
import { useT } from "../lib/lang";
import LanguageSwitch from "./language-switch";
import Logo from "./logo";
import ThemeSwitch from "./theme-switch";
import SignOut from "./sign-out";

// The sections of the main menu (4.1 Shared elements). The admin area shows for an admin, from the sign-in answer.
export type Section = "workflows" | "templates" | "services" | "notices" | "account" | "users" | "adminServices" | "audit";
type Crumb = { label: string; href?: string };

// Shell is the frame of every signed-in screen: the main menu beside the screen, its title and its actions.
export default function Shell({
  current,
  title,
  subtitle,
  crumbs,
  actions,
  children,
}: {
  current: Section;
  title: string;
  subtitle?: ReactNode;
  crumbs?: Crumb[];
  actions?: ReactNode;
  children: ReactNode;
}) {
  const { t } = useT();
  const queryClient = useQueryClient();
  const me = queryClient.getQueryData<components["schemas"]["UserOutput"]>(["me"]);
  const item = (section: Section, href: string, label: string) => (
    <Link href={href} className="nav-link" aria-current={current === section ? "page" : undefined}>
      {label}
    </Link>
  );

  return (
    <div className="shell">
      <a className="skip-link" href="#content">
        {t("common.skip")}
      </a>
      <aside className="sidebar">
        <Link href="/workflows" className="brand">
          <Logo />
          {t("app.name")}
        </Link>
        <nav aria-label={t("nav.main")}>
          {item("workflows", "/workflows", t("nav.workflows"))}
          {item("templates", "/templates", t("nav.templates"))}
          {item("services", "/services", t("nav.services"))}
          {item("notices", "/notices", t("nav.notices"))}
          {item("account", "/account", t("nav.account"))}
        </nav>
        {me?.role === "admin" && (
          <>
            <p className="nav-group">{t("nav.admin")}</p>
            <nav aria-label={t("nav.admin")}>
              {item("users", "/admin/users", t("nav.users"))}
              {item("adminServices", "/admin/services", t("nav.services"))}
              {item("audit", "/admin/audit", t("nav.auditLog"))}
            </nav>
          </>
        )}
        <div className="sidebar-foot">
          <LanguageSwitch />
          <ThemeSwitch />
          <SignOut />
        </div>
      </aside>
      <main id="content" className="content" tabIndex={-1}>
        {crumbs && (
          <nav aria-label={t("common.breadcrumb")} className="crumbs">
            <ol>
              {crumbs.map((c, i) => (
                <li key={c.label}>{c.href && i < crumbs.length - 1 ? <Link href={c.href}>{c.label}</Link> : <span aria-current={i === crumbs.length - 1 ? "page" : undefined}>{c.label}</span>}</li>
              ))}
            </ol>
          </nav>
        )}
        <div className="page-head">
          <div>
            <h1>{title}</h1>
            {subtitle && <p>{subtitle}</p>}
          </div>
          {actions && <div className="actions-row">{actions}</div>}
        </div>
        {children}
      </main>
    </div>
  );
}
