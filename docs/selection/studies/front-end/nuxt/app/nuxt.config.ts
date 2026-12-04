export default defineNuxtConfig({
  compatibilityDate: "2026-12-01",
  modules: ["@nuxtjs/i18n", "@nuxt/eslint"],
  css: ["@vue-flow/core/dist/style.css", "@vue-flow/core/dist/theme-default.css"],
  app: { head: { title: "AREA - Nuxt spike" } },
  // NUXT_API_URL overrides it at run time.
  runtimeConfig: { apiUrl: "http://localhost:8080" },
  // Checkpoint F5: no language in the URL; the choice is kept in a cookie,
  // which the server reads, so the first HTML is already in that language.
  i18n: {
    strategy: "no_prefix",
    defaultLocale: "en",
    locales: [
      { code: "en", language: "en", name: "English", file: "en.json" },
      { code: "fr", language: "fr", name: "Français", file: "fr.json" },
    ],
    detectBrowserLanguage: { useCookie: true, cookieKey: "i18n_locale", redirectOn: "root" },
  },
});
