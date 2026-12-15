"use client";

import type { UseQueryResult } from "@tanstack/react-query";
import { errorCode, signedOut } from "../lib/api";
import { useT } from "../lib/lang";
import { message } from "../lib/messages";

// QueryState shows the loading and failed states of a page's data (4.1 States). Loading keeps the layout with
// placeholders that screen readers skip; failed says what happened and offers a retry. The page shows the others.
export default function QueryState({ query }: { query: UseQueryResult<unknown> }) {
  const { t } = useT();
  if (query.isPending)
    return (
      <div className="card" aria-busy="true">
        <p role="status" className="muted">
          {t("common.loading")}
        </p>
        <div className="skeleton" aria-hidden="true" />
        <div className="skeleton" aria-hidden="true" style={{ width: "70%" }} />
        <div className="skeleton" aria-hidden="true" style={{ width: "40%" }} />
      </div>
    );
  if (query.isError && !signedOut(query.error))
    return (
      <div className="banner banner-danger" role="alert">
        <p>
          {message(t, errorCode(query.error))}
        </p>
        <button type="button" className="link-button banner-action" onClick={() => query.refetch()}>
          {t("common.retry")}
        </button>
      </div>
    );
  return null;
}
