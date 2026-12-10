import { fireEvent, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { answer, problem, renderPage, requests, route, search, serverURL } from "../../../../test/setup";
import RunHistory from "./page";

const run = { id: "r1", started_at: "2026-12-12T09:00:05Z", triggered_by: "Every 1 minutes", outcome: "succeeded" };

// Test case 7.
test("loading, then empty", async () => {
  route.params = { id: "w1" };
  answer(200, { runs: [], next_page: null });
  renderPage(<RunHistory />);
  expect(screen.getByRole("status").textContent).toBe("Loading…");
  expect(await screen.findByText("This workflow has not run yet.")).toBeTruthy();
  expect(requests[0].url).toBe(`${serverURL}/workflows/w1/runs?page=1`);
});

test("each run links to its page; the pages link to each other", async () => {
  route.params = { id: "w1" };
  search.params = new URLSearchParams("page=2");
  answer(200, { runs: [run], next_page: 3 });
  renderPage(<RunHistory />);
  const link = await screen.findByRole("link", { name: new Date(run.started_at).toLocaleString() });
  expect(link.getAttribute("href")).toBe("/runs/r1");
  expect(screen.getByText("succeeded")).toBeTruthy();
  expect(screen.getByRole("link", { name: "Previous page" }).getAttribute("href")).toBe("/workflows/w1/runs?page=1");
  expect(screen.getByRole("link", { name: "Next page" }).getAttribute("href")).toBe("/workflows/w1/runs?page=3");
  expect(requests[0].url).toBe(`${serverURL}/workflows/w1/runs?page=2`);
});

test("a failed history offers Try again, which asks again", async () => {
  route.params = { id: "w1" };
  problem(500, "internal_error");
  answer(200, { runs: [run], next_page: null });
  renderPage(<RunHistory />);
  fireEvent.click(await screen.findByRole("button", { name: "Try again" }));
  expect(await screen.findByText("succeeded")).toBeTruthy();
  expect(screen.queryByRole("link", { name: "Next page" })).toBeNull();
  expect(screen.queryByRole("link", { name: "Previous page" })).toBeNull();
});
