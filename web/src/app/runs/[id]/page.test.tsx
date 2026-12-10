import { fireEvent, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { answer, problem, renderPage, requests, route, serverURL } from "../../../test/setup";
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
    { node: "clock", service: "timeblock", action: "every", outcome: "succeeded" },
    { node: "first_message", service: "discord", reaction: "send_message", outcome: "succeeded" },
    { node: "check", type: "condition", branch: "then", outcome: "succeeded" },
    { node: "second_message", service: "discord", reaction: "send_message", outcome: "failed", error: "Unknown Webhook (HTTP 404)" },
  ],
};

// Test case 8.
test("each step in order, with its outcome, the branch of check and the error", async () => {
  route.params = { id: "r1" };
  answer(200, { run });
  renderPage(<Run />);
  expect(await screen.findByRole("heading", { name: "Run of Saturday ping" })).toBeTruthy();
  const steps = screen.getAllByRole("listitem").map((li) => li.textContent);
  expect(steps).toEqual([
    "clock (timeblock every): succeeded",
    "first_message (discord send_message): succeeded",
    "check (condition): succeeded, took the then branch",
    "second_message (discord send_message): failed. Error: Unknown Webhook (HTTP 404)",
  ]);
  expect(screen.getByText(/Outcome: failed/)).toBeTruthy();
  expect(requests[0].url).toBe(`${serverURL}/runs/r1`);
});

test("Reload asks again", async () => {
  route.params = { id: "r1" };
  answer(200, { run: { ...run, outcome: "running", finished_at: undefined, steps: [] } });
  answer(200, { run });
  renderPage(<Run />);
  await screen.findByText(/Outcome: running/);
  fireEvent.click(screen.getByRole("button", { name: "Reload" }));
  expect(await screen.findByText(/Outcome: failed/)).toBeTruthy();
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
  expect(await screen.findByRole("heading", { name: "Run of Saturday ping" })).toBeTruthy();
});
