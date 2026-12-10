"use client";

import { useQuery } from "@tanstack/react-query";
import SignOut from "../../components/sign-out";
import { ApiError, call, useApi } from "../../lib/api";
import { message } from "../../lib/messages";

// SCR-08. Workflows. A placeholder until AREA-312 lists them: loading the list checks the session,
// and a 401 sends the visitor to /sign-in (app/providers.tsx).
export default function Workflows() {
  const api = useApi();
  const workflows = useQuery({ queryKey: ["workflows"], queryFn: () => call(api.GET("/workflows")) });

  return (
    <main>
      <h1>Workflows</h1>
      <SignOut />
      {workflows.isPending && <p role="status">Loading…</p>}
      {workflows.isError && !(workflows.error instanceof ApiError && workflows.error.response.status === 401) && (
        <p role="alert">
          {message()} <button onClick={() => workflows.refetch()}>Try again</button>
        </p>
      )}
    </main>
  );
}
