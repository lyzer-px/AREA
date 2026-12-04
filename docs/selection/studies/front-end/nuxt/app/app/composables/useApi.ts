// Typed client generated from mock-api/openapi.json (checkpoint F6).
import createClient from "openapi-fetch";
import type { paths } from "~/api-schema";

// On the server: the API directly, with the user's cookie relayed.
// In the browser: same origin, forwarded by server/routes/api/[...path].ts.
export function useApi() {
  if (import.meta.server) {
    const { apiUrl } = useRuntimeConfig();
    return createClient<paths>({ baseUrl: apiUrl, headers: useRequestHeaders(["cookie"]) });
  }
  return createClient<paths>({ baseUrl: "/api" });
}
