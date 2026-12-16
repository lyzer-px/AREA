import { fireEvent, screen, waitFor } from "@testing-library/react";
import { beforeEach, expect, test, vi } from "vitest";
import {
  answer,
  answerAt,
  problem,
  renderPage,
  requests as all,
  route,
  serverURL,
} from "../../../test/setup";
import Run from "./page";

const run = {
  id: "r1",
  workflow_id: "w1",
  workflow_name: "Saturday ping",
  triggered_by: "Every 1 minutes",
  outcome: "failed",
  started_at: "2026-12-12T09:00:05Z",
  finished_at: "2026-12-12T09:00:06Z",
  steps: [
    {
      node: "clock",
      service: "timeblock",
      action: "every",
      outcome: "succeeded",
    },
    {
      node: "first_message",
      service: "discord",
      reaction: "send_message",
      outcome: "succeeded",
    },
    { node: "check", type: "condition", branch: "then", outcome: "succeeded" },
    {
      node: "second_message",
      service: "discord",
      reaction: "send_message",
      outcome: "failed",
      error: "Unknown Webhook (HTTP 404)",
    },
  ],
};

// The catalogue answers by path, and is left out of `requests`: the steps show its names.
const requests = new Proxy(all, {
  get: (target, key) =>
    Reflect.get(
      target.filter((r) => !r.url.endsWith("/services")),
      key,
    ),
});
beforeEach(() =>
  answerAt("/services", 200, {
    services: [
      {
        id: "timeblock",
        name: "Time block",
        actions: [{ id: "every", name: "Every" }],
        reactions: [],
      },
      {
        id: "discord",
        name: "Discord",
        actions: [],
        reactions: [{ id: "send_message", name: "Send a message" }],
      },
    ],
  }),
);
const title = new Date(run.started_at).toLocaleDateString("en", {
  weekday: "short",
});

// Test case 8.
test("each step in order, with its outcome, the branch of check and the error", async () => {
  route.params = { id: "r1" };
  answer(200, { run });
  renderPage(<Run />);
  expect(
    await screen.findByRole("heading", {
      name: new RegExp(`^${title} 12 Dec, `),
    }),
  ).toBeTruthy();
  expect(
    screen.getByRole("link", { name: "Saturday ping" }).getAttribute("href"),
  ).toBe("/workflows/w1");
  expect(
    screen.getByRole("link", { name: "Run history" }).getAttribute("href"),
  ).toBe("/workflows/w1/runs");
  await screen.findByText("Trigger · Time block · Every");
  const steps = Array.from(document.querySelectorAll("li.step")).map(
    (li) => li.querySelector("div")?.textContent,
  );
  expect(steps).toEqual([
    "Trigger · Time block · EverySucceeded",
    "Discord · Send a messageSucceeded",
    "Condition · checkSucceeded · followed the then branch",
    "Discord · Send a messageFailed",
  ]);
  expect(document.querySelector(".run-step-error")?.textContent).toBe(
    "Unknown Webhook (HTTP 404)",
  );
  expect(document.querySelector(".pill-danger")?.textContent).toContain(
    "Failed",
  );
  expect(requests[0].url).toBe(`${serverURL}/runs/r1`);
});

test("Reload asks again", async () => {
  route.params = { id: "r1" };
  answer(200, {
    run: { ...run, outcome: "running", finished_at: undefined, steps: [] },
  });
  answer(200, { run });
  renderPage(<Run />);
  await waitFor(() =>
    expect(document.querySelector(".pill-accent")?.textContent).toContain(
      "Running",
    ),
  );
  fireEvent.click(screen.getByRole("button", { name: "Reload" }));
  await waitFor(() =>
    expect(document.querySelector(".pill-danger")?.textContent).toContain(
      "Failed",
    ),
  );
  expect(requests).toHaveLength(2);
});

// Test case 7.
test("loading, then failed: Try again asks again", async () => {
  route.params = { id: "r1" };
  problem(500, "internal_error");
  answer(200, { run });
  renderPage(<Run />);
  expect(screen.getByRole("status").textContent).toBe("Loading…");
  fireEvent.click(await screen.findByRole("button", { name: "Try again" }));
  expect(
    await screen.findByRole("heading", {
      name: new RegExp(`^${title} 12 Dec, `),
    }),
  ).toBeTruthy();
});

// SCR-23: no answer at all says the server cannot be reached, and Retry asks again.
test("an unreachable server offers Retry", async () => {
  route.params = { id: "r1" };
  vi.mocked(fetch).mockRejectedValueOnce(new TypeError("Failed to fetch"));
  answer(200, { run });
  renderPage(<Run />);
  expect((await screen.findByRole("alert")).textContent).toContain("Can’t reach the server");
  fireEvent.click(screen.getByRole("button", { name: "Retry" }));
  expect(await screen.findByText("Trigger · Time block · Every")).toBeTruthy();
});
