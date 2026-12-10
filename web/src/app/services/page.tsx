"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useSearchParams } from "next/navigation";
import { useEffect, useState } from "react";
import type { components } from "../../api/schema";
import ConfirmDialog from "../../components/confirm-dialog";
import Nav from "../../components/nav";
import QueryState from "../../components/query-state";
import { call, errorCode, signedOut, useApi, useServerURL } from "../../lib/api";
import { message } from "../../lib/messages";

type Service = components["schemas"]["ServiceSummary"];

// SCR-13. Services: each service and the user's connection to it; connect (UC-S2) and disconnect (UC-S3).
export default function Services() {
  const api = useApi();
  const serverURL = useServerURL();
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
    <main>
      <Nav />
      <h1>Services</h1>
      {back.connected && <p role="status">{name(back.connected)} connected.</p>}
      {back.error && <p role="alert">{message(back.error)}</p>}
      {disconnect.isError && !signedOut(disconnect.error) && <p role="alert">{message(errorCode(disconnect.error))}</p>}
      {disconnect.isSuccess && (
        <div role="status">
          <p>{disconnect.variables.name} disconnected.</p>
          {(disconnect.data.disabled_workflows ?? []).length > 0 && (
            <>
              <p>These workflows were switched off:</p>
              <ul>
                {disconnect.data.disabled_workflows?.map((w) => (
                  <li key={w.id}>{w.name}</li>
                ))}
              </ul>
            </>
          )}
          {disconnect.data.revoke_failed && <p>Remove AREA in {disconnect.variables.name}’s settings: the server could not do it.</p>}
        </div>
      )}
      <QueryState query={services} />
      <ul>
        {list.map((s) => (
          <li key={s.id}>
            <h2>{s.name}</h2>
            <p>{s.description}</p>
            <Connection service={s} serverURL={serverURL} onDisconnect={() => setConfirming(s)} />
          </li>
        ))}
      </ul>
      {confirming && (
        <ConfirmDialog
          title={`Disconnect ${confirming.name}?`}
          confirm="Disconnect"
          onCancel={() => setConfirming(null)}
          onConfirm={() => {
            disconnect.mutate(confirming);
            setConfirming(null);
          }}
        >
          <p>The workflows using {confirming.name} will be switched off.</p>
        </ConfirmDialog>
      )}
    </main>
  );
}

function Connection({ service: s, serverURL, onDisconnect }: { service: Service; serverURL: string; onDisconnect: () => void }) {
  // The time block is the only service of the catalogue with no account.
  if (s.id === "timeblock") return <p>No account needed.</p>;
  if (!s.enabled) return <p>{s.name} is not available on this server.</p>;
  // Connecting is a page the browser opens, not a call: the server sends it on to the service (UC-S2).
  const connect = `${serverURL}/services/${s.id}/connect`;
  if (s.connection === "active")
    return (
      <p>
        Connected as {s.account_name}.{" "}
        <button type="button" onClick={onDisconnect}>
          Disconnect
        </button>
      </p>
    );
  if (s.connection === "revoked")
    return (
      <p>
        {s.name} ended AREA’s access. <a href={connect}>Reconnect</a>
      </p>
    );
  return (
    <p>
      Not connected. <a href={connect}>Connect</a>
    </p>
  );
}
