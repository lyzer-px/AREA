// Locale from the NEXT_LOCALE cookie, set by the language switcher (checkpoint F5).
// Read on the server, so the first HTML is already in the chosen language.
import { cookies } from "next/headers";
import { getRequestConfig } from "next-intl/server";

export const locales = ["en", "fr"] as const;

export default getRequestConfig(async () => {
  const value = (await cookies()).get("NEXT_LOCALE")?.value;
  const locale = value === "fr" ? "fr" : "en";
  return { locale, messages: (await import(`../messages/${locale}.json`)).default };
});
