"use client";

import Link from "next/link";
import { useState } from "react";
import { accessOf, type Catalogue, type Summary } from "../lib/catalogue";
import { useT } from "../lib/lang";

// Picker lists what a node can be: the Actions of the services for the trigger, their REActions after it, and
// Condition where one can go (the end of the line, when there is none yet). A service not connected is marked.
export default function Picker({
  kind,
  allowCondition,
  catalogue,
  onPick,
  onCondition,
  onClose,
}: {
  kind: "trigger" | "reaction";
  allowCondition: boolean;
  catalogue: Catalogue;
  onPick: (service: string, op: string) => void;
  onCondition: () => void;
  onClose: () => void;
}) {
  const { t } = useT();
  const [query, setQuery] = useState("");
  const q = query.trim().toLowerCase();
  const ops = (s: Summary) => (kind === "trigger" ? s.actions : s.reactions) ?? [];
  const match = (s: Summary, name: string) => !q || `${s.name} ${name}`.toLowerCase().includes(q);
  const services = catalogue.services.filter((s) => ops(s).some((o) => match(s, o.name)));

  return (
    <aside
      className="side"
      aria-labelledby="picker-title"
      onKeyDown={(e) => {
        if (e.key === "Escape") onClose();
      }}
    >
      <div className="side-head">
        <h2 id="picker-title">{kind === "trigger" ? t("builder.addTrigger") : t("builder.addReaction")}</h2>
        <button type="button" className="link-button" aria-label={t("common.close")} onClick={onClose}>
          ×
        </button>
      </div>
      {kind === "trigger" && <p className="muted picker-lead">{t("builder.pickerLead")}</p>}
      <input type="search" className="picker-search" aria-label={t("builder.search")} placeholder={t("builder.search")} value={query} onChange={(e) => setQuery(e.target.value)} />

      {allowCondition && (
        <section aria-labelledby="picker-flow">
          <h3 id="picker-flow">{t("builder.flow")}</h3>
          <button type="button" className="pick" onClick={onCondition}>
            <strong>{t("builder.condition")}</strong>
            <span>{t("builder.conditionHint")}</span>
          </button>
        </section>
      )}

      {services.map((s) => {
        const access = accessOf(s);
        return (
          <section key={s.id} aria-labelledby={`picker-${kind}-${s.id}`}>
            <h3 id={`picker-${kind}-${s.id}`} className="picker-service">
              {s.name}
              {access === "connected" && <span className="pill pill-success">{t("status.connected")}</span>}
              {access === "lost" && <span className="pill pill-danger">{t("status.accessLost")}</span>}
              {access === "notConnected" && (
                <span className="pill pill-warn">
                  {t("status.notConnected")} · <Link href="/services">{t("builder.connectService")}</Link>
                </span>
              )}
            </h3>
            {!s.enabled && <p className="muted">{t("builder.disabled")}</p>}
            <ul className="pick-list">
              {ops(s)
                .filter((o) => match(s, o.name))
                .map((o) => (
                  <li key={o.id}>
                    <button type="button" className="pick" disabled={!s.enabled} onClick={() => onPick(s.id, o.id)}>
                      <strong>{o.name}</strong>
                      <span>{o.description}</span>
                    </button>
                  </li>
                ))}
            </ul>
          </section>
        );
      })}
    </aside>
  );
}
