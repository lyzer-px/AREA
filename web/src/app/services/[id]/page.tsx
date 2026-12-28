"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useParams } from "next/navigation";
import { useState } from "react";
import type { components } from "../../../api/schema";
import ConfirmDialog from "../../../components/confirm-dialog";
import { WarnIcon } from "../../../components/icons";
import QueryState from "../../../components/query-state";
import Shell from "../../../components/shell";
import { call, errorCode, signedOut, useApi, useServerURL } from "../../../lib/api";
import { serviceLetter } from "../../../lib/catalogue";
import { useT } from "../../../lib/lang";
import { message } from "../../../lib/messages";

type Field = components["schemas"]["FieldOutput"];
type Key = components["schemas"]["KeyOutput"];
type Op = { name: string; detection?: components["schemas"]["ActionOutput"]["detection"]; fields: Field[] | null; publishes: Key[] | null };

// A field's name as a person reads it: issue_number shows "Issue number".
const label = (name: string) => (name.charAt(0).toUpperCase() + name.slice(1)).replace(/_/g, " ");

// One Action or REAction: its name, how the server notices it, its fields and the keys it publishes.
function Operation({ op }: { op: Op }) {
  const { t } = useT();
  const detection = { webhook: t("services.webhook"), push: t("services.push"), clock: t("services.clock"), polling: "polling" } as const;
  return (
    <li className="svd-op">
      <h3>
        {op.name}
        {op.detection && <span className={op.detection === "polling" ? "svd-pill" : "svd-pill svd-pill-info"}>{detection[op.detection]}</span>}
      </h3>
      {op.fields && op.fields.length > 0 && (
        <p className="svd-fields">
          {t("services.fields")}{" "}
          {op.fields.map((f, i) => (
            <span key={f.name}>
              {i > 0 && ", "}
              <strong>{label(f.name)}</strong>
              {f.required && ` ${t("services.required")}`}
            </span>
          ))}
        </p>
      )}
      {op.publishes && op.publishes.length > 0 && (
        <>
          <p className="svd-label">{t("services.publishes")}</p>
          <ul className="svd-keys">
            {op.publishes.map((k) => (
              <li key={k.key}>{k.key}</li>
            ))}
          </ul>
        </>
      )}
    </li>
  );
}

// SCR-14. A service: what can start a workflow (Actions) and what a workflow can do (REActions).
export default function ServiceDetail() {
  const api = useApi();
  const serverURL = useServerURL();
  const queryClient = useQueryClient();
  const { t } = useT();
  const { id } = useParams<{ id: string }>();
  const service = useQuery({ queryKey: ["services", id], queryFn: () => call(api.GET("/services/{id}", { params: { path: { id } } })) });
  // The detail does not name its operations: the list does, in the same order (see lookupOp).
  const list = useQuery({ queryKey: ["services"], queryFn: () => call(api.GET("/services")) });
  const workflows = useQuery({ queryKey: ["workflows"], queryFn: () => call(api.GET("/workflows")) });
  const [confirming, setConfirming] = useState(false);
  const disconnect = useMutation({
    mutationFn: () => call(api.DELETE("/services/{id}/connection", { params: { path: { id } } })),
    onSettled: () => Promise.all([queryClient.invalidateQueries({ queryKey: ["services"] }), queryClient.invalidateQueries({ queryKey: ["workflows"] })]),
  });
  const s = service.data;
  const summary = list.data?.services?.find((x) => x.id === id);
  const named = (ops: Omit<Op, "name">[] | null, names: { name: string }[] | null | undefined): Op[] =>
    (ops ?? []).map((o, i) => ({ ...o, name: names?.[i]?.name ?? "" }));
  const paused = (workflows.data?.workflows ?? []).filter((w) => w.notices?.some((n) => n.kind === "reconnect" && n.service === id)).length;
  const connect = `${serverURL}/services/${id}/connect`;

  return (
    <Shell
      current="services"
      title={s?.name ?? t("services.title")}
      subtitle={s?.description}
      icon={
        s && (
          <span className={`svc-avatar svd-avatar svc-avatar-${s.id}`} aria-hidden="true">
            {serviceLetter(s)}
          </span>
        )
      }
      crumbs={[{ label: t("services.back"), href: "/services" }, { label: s?.name ?? t("services.title") }]}
    >
      <QueryState query={service} />
      {s && (
        <div className="svd">
          {disconnect.isError && !signedOut(disconnect.error) && (
            <p role="alert" className="banner banner-danger">
              {message(t, errorCode(disconnect.error))}
            </p>
          )}
          {disconnect.isSuccess && (
            <p role="status" className="banner banner-success">
              {t("services.disconnected", { name: s.name })}
            </p>
          )}
          {s.enabled && s.connection === "revoked" && (
            <p className="svd-banner">
              <WarnIcon />
              <span>
                {t("services.lostOn", { name: s.name })}{" "}
                {paused === 0 ? t("services.pausedNone") : paused === 1 ? t("services.pausedOne") : t("services.pausedMany", { count: paused })}{" "}
                {s.account_name && (
                  <>
                    {t("services.connectedAsShort")} <strong>{s.account_name}</strong>.
                  </>
                )}
              </span>
            </p>
          )}
          {s.enabled && s.id !== "timeblock" && (
            <div className="svd-buttons">
              {s.connection !== "active" && (
                <a className="btn btn-primary" href={connect}>
                  {s.connection === "revoked" ? t("services.reconnect") : t("services.connect")}
                </a>
              )}
              {s.connection !== "none" && (
                <button type="button" className="btn btn-danger-outline svd-disconnect" onClick={() => setConfirming(true)}>
                  {t("services.disconnect")}
                </button>
              )}
            </div>
          )}
          <div className="svd-grid">
            <section className="svd-card" aria-labelledby="svd-actions">
              <h2 id="svd-actions">{t("services.triggers")}</h2>
              <ul>
                {named(s.actions, summary?.actions).map((a, i) => (
                  <Operation key={i} op={a} />
                ))}
              </ul>
            </section>
            <section className="svd-card" aria-labelledby="svd-reactions">
              <h2 id="svd-reactions">{t("services.reactionsTitle")}</h2>
              <ul>
                {named(s.reactions, summary?.reactions).map((r, i) => (
                  <Operation key={i} op={r} />
                ))}
              </ul>
            </section>
          </div>
        </div>
      )}
      {confirming && s && (
        <ConfirmDialog
          title={t("services.disconnectTitle", { name: s.name })}
          confirm={t("services.disconnect")}
          danger
          onCancel={() => setConfirming(false)}
          onConfirm={() => {
            disconnect.mutate();
            setConfirming(false);
          }}
        >
          <p>{t("services.disconnectBody", { name: s.name })}</p>
        </ConfirmDialog>
      )}
    </Shell>
  );
}
