"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useEffect, useState } from "react";
import type { components } from "../../api/schema";
import ConfirmDialog from "../../components/confirm-dialog";
import QueryState from "../../components/query-state";
import Shell from "../../components/shell";
import { call, errorCode, signedOut, useApi, useServerURL } from "../../lib/api";
import { useT } from "../../lib/lang";
import { message } from "../../lib/messages";

type Service = components["schemas"]["ServiceSummary"];

// SCR-13. Services: each service and the user's connection to it; connect (UC-S2) and disconnect (UC-S3).
export default function Services() {
  const api = useApi();
  const serverURL = useServerURL();
  const { t } = useT();
  const queryClient = useQueryClient();
  const params = useSearchParams();
  // The server sends the browser back with ?connected=<id> or ?error=<code>: shown once, then dropped from the address bar.
  const [back] = useState(() => ({ connected: params.get("connected"), error: params.get("error") }));
  useEffect(() => {
    if (back.connected || back.error) window.history.replaceState(null, "", "/services");
  }, [back]);

  const services = useQuery({ queryKey: ["services"], queryFn: () => call(api.GET("/services")) });
  const [confirming, setConfirming] = useState<Service | null>(null);
  const disconnect = useMutation({
    mutationFn: (s: Service) => call(api.DELETE("/services/{id}/connection", { params: { path: { id: s.id } } })),
    onSettled: () => Promise.all([queryClient.invalidateQueries({ queryKey: ["services"] }), queryClient.invalidateQueries({ queryKey: ["workflows"] })]),
  });
  const list = services.data?.services ?? [];
  const name = (id: string) => list.find((s) => s.id === id)?.name ?? id;

  return (
    <Shell current="services" title={t("services.title")} subtitle={t("services.subtitle")}>
      {back.connected && (
        <p role="status" className="banner banner-success">
          {t("services.connected", { name: name(back.connected) })}
        </p>
      )}
      {back.error && (
        <p role="alert" className="banner banner-danger">
          {message(t, back.error)}
        </p>
      )}
      {disconnect.isError && !signedOut(disconnect.error) && (
        <p role="alert" className="banner banner-danger">
          {message(t, errorCode(disconnect.error))}
        </p>
      )}
      {disconnect.isSuccess && (
        <div role="status" className="banner banner-success">
          <p>{t("services.disconnected", { name: disconnect.variables.name })}</p>
          {(disconnect.data.disabled_workflows ?? []).length > 0 && (
            <>
              <p>{t("services.switchedOff")}</p>
              <ul>
                {disconnect.data.disabled_workflows?.map((w) => (
                  <li key={w.id}>{w.name}</li>
                ))}
              </ul>
            </>
          )}
          {disconnect.data.revoke_failed && <p>{t("services.revokeFailed", { name: disconnect.variables.name })}</p>}
        </div>
      )}
      <QueryState query={services} />
      <ul className="card-grid">
        {list.map((s) => (
          <li key={s.id} className="card">
            <h2>{s.name}</h2>
            <p className="muted">{s.description}</p>
            <Connection service={s} serverURL={serverURL} onDisconnect={() => setConfirming(s)} />
            <p>
              <Link href={`/services/${s.id}`}>{t("services.details")}</Link>
            </p>
          </li>
        ))}
      </ul>
      {confirming && (
        <ConfirmDialog
          title={t("services.disconnectTitle", { name: confirming.name })}
          confirm={t("services.disconnect")}
          danger
          onCancel={() => setConfirming(null)}
          onConfirm={() => {
            disconnect.mutate(confirming);
            setConfirming(null);
          }}
        >
          <p>{t("services.disconnectBody", { name: confirming.name })}</p>
        </ConfirmDialog>
      )}
    </Shell>
  );
}

function Connection({ service: s, serverURL, onDisconnect }: { service: Service; serverURL: string; onDisconnect: () => void }) {
  const { t } = useT();
  // The time block is the only service of the catalogue with no account.
  if (s.id === "timeblock") return <p className="muted">{t("services.alwaysAvailable")}</p>;
  if (!s.enabled) return <p className="muted">{t("err.service_not_configured")}</p>;
  // Connecting is a page the browser opens, not a call: the server sends it on to the service (UC-S2).
  const connect = `${serverURL}/services/${s.id}/connect`;
  if (s.connection === "active")
    return (
      <div className="actions-row">
        <span className="pill pill-success">
          <span aria-hidden="true">✓</span> {t("status.connected")}
        </span>
        <span>{t("services.connectedAs", { account: s.account_name ?? "" })}</span>
        <button type="button" className="btn btn-danger-outline btn-small" onClick={onDisconnect}>
          {t("services.disconnect")}
        </button>
      </div>
    );
  if (s.connection === "revoked")
    return (
      <div className="banner banner-warn">
        <p>{t("services.accessLost", { name: s.name })}</p>
        <a className="btn btn-small" href={connect}>
          {t("services.reconnect")}
        </a>
      </div>
    );
  return (
    <div className="actions-row">
      <span className="pill">
        <span aria-hidden="true">○</span> {t("status.notConnected")}
      </span>
      <a className="btn btn-primary btn-small" href={connect}>
        {t("services.connect")}
      </a>
    </div>
  );
}
