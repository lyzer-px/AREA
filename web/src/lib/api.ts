"use client";

import createClient from "openapi-fetch";
import { createContext, useContext, useMemo } from "react";
import type { components, paths } from "../api/schema";

export type Problem = components["schemas"]["Problem"];

// An answer that is not a success: its problem body and the response, for its status and headers.
export class ApiError extends Error {
  constructor(
    readonly problem: Problem,
    readonly response: Response,
  ) {
    super(problem.code);
  }
}

// The API's address, read by the root layout at request time (ADR 0020).
export const ServerURL = createContext("");

export function useServerURL(): string {
  return useContext(ServerURL);
}

// The browser calls the API itself, with the area_session cookie (ADR 0020).
export function useApi() {
  const baseUrl = useServerURL();
  return useMemo(() => createClient<paths>({ baseUrl, credentials: "include" }), [baseUrl]);
}

// call returns the body of a success, and throws ApiError otherwise.
export async function call<D>(request: Promise<{ data?: D; error?: unknown; response: Response }>): Promise<D> {
  const { data, error, response } = await request;
  if (!response.ok) {
    const problem = typeof error === "object" && error !== null ? (error as Problem) : ({ code: "", type: "" } as Problem);
    throw new ApiError(problem, response);
  }
  return data as D;
}

// The field of a problem's errors entry: `body.username` is the field `username`.
export function fieldErrors(error: unknown): Record<string, string | undefined> {
  if (!(error instanceof ApiError)) return {};
  return Object.fromEntries((error.problem.errors ?? []).map((e) => [e.location?.replace(/^body\./, "") ?? "", e.message]));
}

// A 401 means the session is gone: app/providers.tsx already goes to /sign-in, so the page shows no error.
export function signedOut(error: unknown): boolean {
  return error instanceof ApiError && error.response.status === 401;
}

// The code of a failed call, for message().
export function errorCode(error: unknown): string | undefined {
  return error instanceof ApiError ? error.problem.code : undefined;
}
