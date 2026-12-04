// Typed clients generated from mock-api/openapi.json (checkpoint F6).
import createClient from "openapi-fetch";
import type { paths } from "./api-schema";

// In the browser: same origin, forwarded to the API by proxy.ts.
export const browserApi = createClient<paths>({ baseUrl: "/api" });

// On the Next.js server: the API directly, with the user's cookie relayed.
export function serverApi(cookie?: string) {
  return createClient<paths>({
    baseUrl: process.env.AREA_API_URL ?? "http://localhost:8080",
    headers: cookie ? { cookie } : {},
  });
}
