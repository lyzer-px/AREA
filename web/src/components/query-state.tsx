"use client";

import type { UseQueryResult } from "@tanstack/react-query";
import { errorCode, signedOut } from "../lib/api";
import { message } from "../lib/messages";

// QueryState shows the loading and failed states of a page's data (4.1 States); the page shows the others.
export default function QueryState({ query }: { query: UseQueryResult<unknown> }) {
  if (query.isPending) return <p role="status">Loading…</p>;
  if (query.isError && !signedOut(query.error))
    return (
      <p role="alert">
        {message(errorCode(query.error))} <button onClick={() => query.refetch()}>Try again</button>
      </p>
    );
  return null;
}
