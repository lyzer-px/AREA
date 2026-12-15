"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect } from "react";
import LanguageSwitch from "../components/language-switch";
import Logo from "../components/logo";
import ThemeSwitch from "../components/theme-switch";
import { call, useApi } from "../lib/api";
import { useT } from "../lib/lang";

const features = [
  { title: "landing.f1Title", text: "landing.f1Text" },
  { title: "landing.f2Title", text: "landing.f2Text" },
  { title: "landing.f3Title", text: "landing.f3Text" },
] as const;

// The home address is the landing page of a visitor. A signed-in user is sent on to the workflows, their first screen.
export default function Home() {
  const api = useApi();
  const router = useRouter();
  const { t } = useT();
  // A visitor has no session, so the 401 is expected here: it must not send them to sign in (meta.handles401).
  const session = useQuery({ queryKey: ["workflows"], queryFn: () => call(api.GET("/workflows")), meta: { handles401: true } });
  useEffect(() => {
    if (session.isSuccess) router.replace("/workflows");
  }, [session.isSuccess, router]);

  return (
    <div className="landing">
      <a className="skip-link" href="#content">
        {t("common.skip")}
      </a>
      <header className="landing-top">
        <Link href="/" className="brand">
          <Logo size={28} />
          {t("app.name")}
        </Link>
        <nav className="landing-nav">
          <LanguageSwitch />
          <ThemeSwitch />
          <Link href="/sign-in" className="btn">
            {t("landing.signIn")}
          </Link>
          <Link href="/register" className="btn btn-primary">
            {t("landing.getStarted")}
          </Link>
        </nav>
      </header>

      <main id="content" className="landing-main" tabIndex={-1}>
        <section className="hero">
          <div>
            <p className="eyebrow">{t("landing.eyebrow")}</p>
            <h1>{t("landing.title")}</h1>
            <p className="lead">{t("landing.lead")}</p>
            <div className="hero-actions">
              <Link href="/register" className="btn btn-primary btn-large">
                {t("landing.getStarted")}
              </Link>
              <Link href="/sign-in" className="btn btn-large">
                {t("landing.signIn")}
              </Link>
            </div>
          </div>

          {/* The product in one picture: a trigger, a condition, a reaction. Decorative: the words say it too. */}
          <figure className="flow" aria-label={t("landing.flowTitle")}>
            <figcaption className="flow-title">{t("landing.flowTitle")}</figcaption>
            <div className="flow-node">
              <span className="flow-avatar flow-avatar-trigger" aria-hidden="true">
                T
              </span>
              <span>
                <strong>{t("landing.flowTrigger")}</strong>
                <small>{t("landing.flowTriggerSub")}</small>
              </span>
            </div>
            <span className="flow-link" aria-hidden="true" />
            <div className="flow-node">
              <span className="flow-avatar flow-avatar-condition" aria-hidden="true">
                IF
              </span>
              <span>
                <strong>{t("builder.condition")}</strong>
                <small>{t("landing.flowCondition")}</small>
              </span>
            </div>
            <span className="flow-link" aria-hidden="true" />
            <div className="flow-node">
              <span className="flow-avatar" aria-hidden="true">
                D
              </span>
              <span>
                <strong>{t("landing.flowReaction")}</strong>
                <small>{t("landing.flowReactionSub")}</small>
              </span>
            </div>
          </figure>
        </section>

        <section className="features" aria-labelledby="features-title">
          <h2 id="features-title">{t("landing.featuresTitle")}</h2>
          <ul className="feature-grid">
            {features.map((f) => (
              <li key={f.title} className="feature">
                <h3>{t(f.title)}</h3>
                <p>{t(f.text)}</p>
              </li>
            ))}
          </ul>
          <p className="services-note">{t("landing.services")}</p>
        </section>

        <section className="cta-band" aria-labelledby="cta-title">
          <h2 id="cta-title">{t("landing.ctaTitle")}</h2>
          <Link href="/register" className="btn btn-primary btn-large">
            {t("landing.getStarted")}
          </Link>
        </section>
      </main>
    </div>
  );
}
