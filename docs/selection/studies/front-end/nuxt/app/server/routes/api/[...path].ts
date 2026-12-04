// /api/* is forwarded to the HTTP API, so the browser keeps the httpOnly
// session cookie on this origin. No rule is applied here (G2, G3).
export default defineEventHandler((event) => {
  const { apiUrl } = useRuntimeConfig(event);
  return proxyRequest(event, apiUrl + event.path.replace(/^\/api/, ""));
});
