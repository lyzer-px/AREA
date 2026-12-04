// Session gate (checkpoint F2). On the first request it runs on the server,
// so a missing or refused session gets a redirect, never the page.
export default defineNuxtRouteMiddleware(async () => {
  const { response } = await useApi().GET("/me");
  if (!response.ok) return navigateTo("/login");
});
