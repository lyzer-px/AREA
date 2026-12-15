"use client";

import { useQuery } from "@tanstack/react-query";
import { useParams } from "next/navigation";
import type { components } from "../../../api/schema";
import QueryState from "../../../components/query-state";
import Shell from "../../../components/shell";
import { call, useApi } from "../../../lib/api";
import { useT } from "../../../lib/lang";

type Field = components["schemas"]["FieldOutput"];
type Key = components["schemas"]["KeyOutput"];

// Fields and published keys of one Action or REAction.
function Parts({ fields, publishes }: { fields: Field[] | null; publishes: Key[] | null }) {
  const { t } = useT();
  return (
    <>
      {fields && fields.length > 0 && (
        <p>
          <strong>{t("services.fields")}</strong>{" "}
          {fields.map((f, i) => (
            <span key={f.name}>
              {i > 0 && ", "}
              <span className="mono">{f.name}</span> ({f.type}
              {f.required && `, ${t("services.required")}`})
            </span>
          ))}
        </p>
      )}
      {publishes && publishes.length > 0 && (
        <p>
          <strong>{t("services.publishes")}</strong>{" "}
          {publishes.map((k, i) => (
            <span key={k.key}>
              {i > 0 && ", "}
              <span className="mono">{k.key}</span> ({k.type})
            </span>
          ))}
        </p>
      )}
    </>
  );
}

// SCR-14. A service: what can start a workflow (Actions) and what a workflow can do (REActions).
export default function ServiceDetail() {
  const api = useApi();
  const { t } = useT();
  const { id } = useParams<{ id: string }>();
  const service = useQuery({ queryKey: ["services", id], queryFn: () => call(api.GET("/services/{id}", { params: { path: { id } } })) });
  const s = service.data;
  const detection = { webhook: t("services.webhook"), push: t("services.push"), clock: t("services.clock"), polling: "polling" } as const;

  return (
    <Shell
      current="services"
      title={s?.name ?? t("services.title")}
      subtitle={s?.description}
      crumbs={[{ label: t("services.back"), href: "/services" }, { label: s?.name ?? t("services.title") }]}
    >
      <QueryState query={service} />
      {s && (
        <>
          <h2>{t("services.triggers")}</h2>
          <div className="card-grid">
            {(s.actions ?? []).map((a, i) => (
              <article key={i} className="card">
                <p>
                  <span className="pill pill-accent">{detection[a.detection]}</span>
                </p>
                <Parts fields={a.fields} publishes={a.publishes} />
              </article>
            ))}
          </div>
          <h2>{t("services.reactionsTitle")}</h2>
          <div className="card-grid">
            {(s.reactions ?? []).map((r, i) => (
              <article key={i} className="card">
                <Parts fields={r.fields} publishes={r.publishes} />
              </article>
            ))}
          </div>
        </>
      )}
    </Shell>
  );
}
