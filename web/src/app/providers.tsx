"use client";

import { MutationCache, QueryCache, QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useState, type ReactNode } from "react";
import ToastProvider from "../components/toast";
import { ApiError, ServerURL } from "../lib/api";
import type { Lang, Theme } from "../lib/i18n";
import { LangProvider } from "../lib/lang";
import { ThemeProvider } from "../lib/theme";

// Providers gives every page the API address, the language and theme in use, the short messages and one query client.
// A 401 means the session is gone: the page goes to /sign-in, unless the call handles it (sign-in itself).
export default function Providers({ serverURL, lang = "en", theme = "system", children }: { serverURL: string; lang?: Lang; theme?: Theme; children: ReactNode }) {
  const router = useRouter();
  const [client] = useState(() => {
    const signedOut = (error: Error, meta?: Record<string, unknown>) => {
      if (error instanceof ApiError && error.response.status === 401 && !meta?.handles401) router.replace("/sign-in");
    };
    return new QueryClient({
      queryCache: new QueryCache({ onError: (error, query) => signedOut(error, query.meta) }),
      mutationCache: new MutationCache({ onError: (error, _vars, _ctx, mutation) => signedOut(error, mutation.meta) }),
      defaultOptions: { queries: { retry: false } },
    });
  });
  return (
    <ServerURL value={serverURL}>
      <LangProvider initial={lang}>
        <ThemeProvider initial={theme}>
          <ToastProvider>
            <QueryClientProvider client={client}>{children}</QueryClientProvider>
          </ToastProvider>
        </ThemeProvider>
      </LangProvider>
    </ServerURL>
  );
}
