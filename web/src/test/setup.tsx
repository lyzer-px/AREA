import { cleanup, render } from "@testing-library/react";
import { StrictMode, type ReactElement } from "react";
import { afterEach, expect, vi } from "vitest";
import Providers from "../app/providers";

// Shared by the page tests: a fake router and API, and each page rendered as the app renders it.

export const serverURL = "http://api.test";

export const router = { push: vi.fn(), replace: vi.fn() };
export const search = { params: new URLSearchParams() };
export const route = { params: {} as Record<string, string> };

vi.mock("next/navigation", () => ({
  useRouter: () => router,
  useSearchParams: () => search.params,
  useParams: () => route.params,
}));

// answer queues the API's next answers; requests keeps what the page sent.
export const requests: Request[] = [];
const answers: (Response | Promise<Response>)[] = [];
const byPath = new Map<string, () => Response>();

// answerAt gives the same answer to every request for a path, for what a page reads more than once or in any order.
export function answerAt(path: string, status: number, body: unknown) {
  byPath.set(path, () => new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } }));
}

export function answer(status: number, body?: unknown, headers?: Record<string, string>) {
  const type = status >= 400 ? "application/problem+json" : "application/json";
  answers.push(new Response(body === undefined ? null : JSON.stringify(body), { status, headers: { "Content-Type": type, ...headers } }));
}

// later queues an answer that only comes when the test calls the returned function.
export function later(status: number): () => void {
  let send = () => {};
  answers.push(new Promise((resolve) => (send = () => resolve(new Response(null, { status })))));
  return send;
}

export function problem(status: number, code: string, errors?: { location: string; message: string }[], headers?: Record<string, string>) {
  answer(status, { type: "about:blank", status, code, detail: "not for the user", errors }, headers);
}

vi.stubGlobal(
  "fetch",
  vi.fn(async (request: Request) => {
    requests.push(request);
    const fixed = byPath.get(new URL(request.url).pathname);
    if (fixed) return fixed();
    return answers.shift() ?? new Response("{}", { status: 500 });
  }),
);

export function renderPage(page: ReactElement) {
  return render(
    <StrictMode>
      <Providers serverURL={serverURL}>{page}</Providers>
    </StrictMode>,
  );
}

// Test case 8: no flow leaves anything in the browser's storage.
afterEach(() => {
  expect(localStorage.length).toBe(0);
  expect(sessionStorage.length).toBe(0);
  cleanup();
  requests.length = 0;
  answers.length = 0;
  byPath.clear();
  router.push.mockReset();
  router.replace.mockReset();
  search.params = new URLSearchParams();
  route.params = {};
  window.history.replaceState(null, "", "/");
});
