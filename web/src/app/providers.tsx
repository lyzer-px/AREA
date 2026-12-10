"use client";

import { MutationCache, QueryCache, QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useState, type ReactNode } from "react";
import { ApiError, ServerURL } from "../lib/api";

// Providers gives every page the API address and one query client.
// A 401 means the session is gone: the page goes to /sign-in, unless the call handles it (sign-in itself).
export default function Providers({ serverURL, children }: { serverURL: string; children: ReactNode }) {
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
      <QueryClientProvider client={client}>{children}</QueryClientProvider>
    </ServerURL>
  );
}
