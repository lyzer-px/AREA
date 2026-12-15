import "./globals.css";
import type { Metadata } from "next";
import { cookies, headers } from "next/headers";
import { connection } from "next/server";
import { Suspense, type ReactNode } from "react";
import { isLang, isTheme, langCookie, pickLang, themeCookie, type Lang, type Theme } from "../lib/i18n";
import Providers from "./providers";

export const metadata: Metadata = {
  title: "AREA",
  description: "Connect your services with workflows",
};

// The language the page starts in: the one kept on the device, else the browser's, else English (UC-A7 1a).
async function startingLang(): Promise<Lang> {
  const saved = (await cookies()).get(langCookie)?.value;
  return isLang(saved) ? saved : pickLang((await headers()).get("accept-language"));
}

// The theme the user chose on this device; system when none was chosen.
async function startingTheme(): Promise<Theme> {
  const saved = (await cookies()).get(themeCookie)?.value;
  return isTheme(saved) ? saved : "system";
}

// The API address, the language and the theme are read at request time, so one image runs on every host (ADR 0020).
async function WithServer({ children }: { children: ReactNode }) {
  await connection();
  const lang = await startingLang();
  const theme = await startingTheme();
  return <Providers serverURL={process.env.AREA_SERVER_URL ?? "http://localhost:8080"} lang={lang} theme={theme}>{children}</Providers>;
}

// The <html lang> is set on the page itself (lib/lang.tsx), once the language is known.
export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="en">
      <body>
        <Suspense>
          <WithServer>{children}</WithServer>
        </Suspense>
      </body>
    </html>
  );
}
