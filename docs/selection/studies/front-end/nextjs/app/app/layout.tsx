import type { Metadata } from "next";
import Link from "next/link";
import { NextIntlClientProvider } from "next-intl";
import { getLocale, getTranslations } from "next-intl/server";
import LanguageSwitcher from "@/components/LanguageSwitcher";

export const metadata: Metadata = { title: "AREA - Next.js spike" };

export default async function RootLayout({ children }: { children: React.ReactNode }) {
  const locale = await getLocale();
  const t = await getTranslations("nav");
  return (
    <html lang={locale}>
      <body>
        <NextIntlClientProvider>
          <header>
            <nav aria-label="Main">
              <Link href="/">{t("home")}</Link> · <Link href="/login">{t("login")}</Link> ·{" "}
              <Link href="/dashboard">{t("dashboard")}</Link>
            </nav>
            <LanguageSwitcher />
          </header>
          <main>{children}</main>
        </NextIntlClientProvider>
      </body>
    </html>
  );
}
