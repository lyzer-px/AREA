"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useEffect, useState } from "react";
import type { components } from "../../api/schema";
import ConfirmDialog from "../../components/confirm-dialog";
import { CheckIcon } from "../../components/icons";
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
          <CheckIcon />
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
      <ul className="svc-grid">
        {list.map((s) => (
          <li key={s.id} className={s.enabled && s.connection === "revoked" ? "svc-card svc-card-lost" : "svc-card"}>
            <div className="svc-head">
              <span className={`svc-avatar svc-avatar-${s.id}`} aria-hidden="true">
                {letter(s)}
              </span>
              <div>
                <h2>{s.name}</h2>
                <State service={s} />
              </div>
            </div>
            <p className="svc-desc">{s.id === "timeblock" ? t("services.timeBlockNote") : s.description}</p>
            <p className="svc-ops">
              <strong>{t("services.actions")}:</strong> {ops(s.actions)}
              <br />
              <strong>{t("services.reactions")}:</strong> {ops(s.reactions)}
            </p>
            <div className="svc-buttons">
              <Connection service={s} serverURL={serverURL} onDisconnect={() => setConfirming(s)} />
              <Link href={`/services/${s.id}`} className="svc-details">
                {t("services.details")}
              </Link>
            </div>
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

// The letter on a service's square, as in the mockups; other services show their first letter.
const letters: Record<string, string> = { gmail: "M", google_calendar: "C" };
const letter = (s: { id: string; name: string }) => letters[s.id] ?? s.name.charAt(0).toUpperCase();

const ops = (list: { name: string }[] | null) => (list && list.length > 0 ? list.map((o) => o.name).join(", ") : "—");

// The line under a service's name: its connection, a symbol and words, never colour alone.
function State({ service: s }: { service: Service }) {
  const { t } = useT();
  const line = (tone: string, symbol: string, text: string) => (
    <p className={`svc-state ${tone}`}>
      {symbol && <span aria-hidden="true">{symbol} </span>}
      <span>{text}</span>
    </p>
  );
  if (s.id === "timeblock") return line("svc-state-ok", "✓", t("services.alwaysAvailable"));
  if (!s.enabled) return line("", "", t("err.service_not_configured"));
  if (s.connection === "active") return line("svc-state-ok", "✓", t("services.connectedAs", { account: s.account_name ?? "" }));
  if (s.connection === "revoked") return line("svc-state-warn", "!", t("services.accessLostShort"));
  return line("", "○", t("status.notConnected"));
}

function Connection({ service: s, serverURL, onDisconnect }: { service: Service; serverURL: string; onDisconnect: () => void }) {
  const { t } = useT();
  // The time block is the only service of the catalogue with no account.
  if (s.id === "timeblock" || !s.enabled) return null;
  // Connecting is a page the browser opens, not a call: the server sends it on to the service (UC-S2).
  const connect = `${serverURL}/services/${s.id}/connect`;
  const disconnect = (
    <button type="button" className="btn" onClick={onDisconnect}>
      {t("services.disconnect")}
    </button>
  );
  if (s.connection === "active") return disconnect;
  if (s.connection === "revoked")
    return (
      <>
        <a className="btn btn-primary" href={connect}>
          {t("services.reconnect")}
        </a>
        {disconnect}
      </>
    );
  return (
    <a className="btn btn-primary" href={connect}>
      {t("services.connect")}
    </a>
  );
}
