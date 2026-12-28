"use client";

import type { UseQueryResult } from "@tanstack/react-query";
import { ApiError, errorCode, signedOut } from "../lib/api";
import { LinkIcon } from "./icons";
import { useT } from "../lib/lang";
import { message } from "../lib/messages";

// QueryState shows the loading and failed states of a page's data (4.1 States). Loading keeps the layout with
// placeholders that screen readers skip; failed says what happened and offers a retry. The page shows the others.
export default function QueryState({
  query,
}: {
  query: UseQueryResult<unknown>;
}) {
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
  // No answer at all (SCR-23): the server cannot be reached.
  if (
    query.isError &&
    query.data === undefined &&
    !(query.error instanceof ApiError)
  )
    return (
      <section className="err-card tone-danger" role="alert">
        <span className="err-icon">
          <LinkIcon />
        </span>
        <h2>{t("errors.unreachableTitle")}</h2>
        <p>{t("errors.unreachableWeb")}</p>
        <button
          type="button"
          className="btn btn-primary"
          onClick={() => query.refetch()}
        >
          {t("errors.retry")}
        </button>
      </section>
    );
  if (query.isError && !signedOut(query.error))
    return (
      <div className="banner banner-danger" role="alert">
        <p>{message(t, errorCode(query.error))}</p>
        <button
          type="button"
          className="link-button banner-action"
          onClick={() => query.refetch()}
        >
          {t("common.retry")}
        </button>
      </div>
    );
  return null;
}
