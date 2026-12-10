import type { Metadata } from "next";
import { connection } from "next/server";
import { Suspense, type ReactNode } from "react";
import Providers from "./providers";

export const metadata: Metadata = {
  title: "AREA",
  description: "Connect your services with workflows",
};

// The API address is read at request time, so one image runs on every host (ADR 0020).
async function WithServer({ children }: { children: ReactNode }) {
  await connection();
  return <Providers serverURL={process.env.AREA_SERVER_URL ?? "http://localhost:8080"}>{children}</Providers>;
}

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
