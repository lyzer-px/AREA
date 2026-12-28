import { useQueries, useQuery } from "@tanstack/react-query";
import type { components } from "../api/schema";
import { call, useApi } from "./api";

export type Summary = components["schemas"]["ServiceSummary"];
export type Detail = components["schemas"]["ServiceDetail"];
export type FieldSpec = components["schemas"]["FieldOutput"];
export type KeySpec = components["schemas"]["KeyOutput"];
export type Catalogue = { services: Summary[]; details: Map<string, Detail> };

// The API does not yet say which services need an account. The time block has none (it has no OAuth), so it is
// never marked Not connected. Replace this with the catalogue's answer when the API gives it.
const withoutAccount = new Set(["timeblock"]);

// The letter on a service's square, as in the mockups; other services show their first letter.
const letters: Record<string, string> = { gmail: "M", google_calendar: "C" };
export const serviceLetter = (s: { id: string; name: string }) => letters[s.id] ?? s.name.charAt(0).toUpperCase();

// The tile of a service on the canvas and in the picker: a letter on its colour, as the SCR-09 mockups draw them.
// A service not listed here gets its initial on a neutral tile.
const brands: Record<string, [string, string]> = {
  discord: ["D", "#4b55c9"],
  gmail: ["M", "#b3261e"],
  github: ["G", "#24292f"],
  google_calendar: ["C", "#1a73c8"],
  spotify: ["S", "#1b7a43"],
  timeblock: ["T", "#3d434c"],
};

export function brandOf(id: string, name = id): { letter: string; color: string } {
  const b = brands[id];
  return { letter: b?.[0] ?? (name.charAt(0).toUpperCase() || "?"), color: b?.[1] ?? "#3d434c" };
}

export type Access = "none" | "connected" | "lost" | "notConnected";

export function accessOf(s: Summary): Access {
  if (withoutAccount.has(s.id)) return "none";
  if (s.connection === "active") return "connected";
  return s.connection === "revoked" ? "lost" : "notConnected";
}

// useCatalogue loads the services and the details of each: the fields and keys of every operation.
export function useCatalogue() {
  const api = useApi();
  const list = useQuery({ queryKey: ["services"], queryFn: () => call(api.GET("/services")) });
  const services = list.data?.services ?? [];
  const details = useQueries({
    queries: services.map((s) => ({
      queryKey: ["services", s.id],
      queryFn: () => call(api.GET("/services/{id}", { params: { path: { id: s.id } } })),
    })),
  });
  const catalogue: Catalogue | undefined = list.data && {
    services,
    details: new Map(
      services.flatMap((s, i): [string, Detail][] => {
        const d = details[i]?.data;
        return d ? [[s.id, d]] : [];
      }),
    ),
  };
  return { list, catalogue };
}

export type Op = { name: string; description: string; fields: FieldSpec[]; publishes: KeySpec[]; loaded: boolean };

// lookupOp finds an operation of a service. The detail lists its operations in the same order as the summary, which
// carries their IDs: that order is how they are matched (the server builds both from the same list).
export function lookupOp(cat: Catalogue | undefined, service: string, op: string, kind: "trigger" | "reaction"): Op | undefined {
  const s = cat?.services.find((x) => x.id === service);
  const ops = kind === "trigger" ? s?.actions : s?.reactions;
  const i = ops?.findIndex((o) => o.id === op) ?? -1;
  if (!s || !ops || i < 0) return undefined;
  const d = cat?.details.get(service);
  const spec = kind === "trigger" ? d?.actions?.[i] : d?.reactions?.[i];
  return { name: ops[i].name, description: ops[i].description, fields: spec?.fields ?? [], publishes: spec?.publishes ?? [], loaded: spec !== undefined };
}
