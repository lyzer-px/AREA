import { fireEvent, screen } from "@testing-library/react";
import { beforeEach, expect, test } from "vitest";
import {
  answer,
  answerAt,
  problem,
  renderPage,
  requests as all,
  route,
  search,
  serverURL,
} from "../../../../test/setup";
import RunHistory from "./page";

const run = {
  id: "r1",
  started_at: "2026-12-12T09:00:05Z",
  triggered_by: "Every 1 minutes",
  outcome: "succeeded",
};

// The workflow's name answers by path, and is left out of `requests`.
const requests = new Proxy(all, {
  get: (target, key) =>
    Reflect.get(
      target.filter((r) => !r.url.endsWith("/workflows/w1")),
      key,
    ),
});
beforeEach(() =>
  answerAt("/workflows/w1", 200, { workflow: { id: "w1", name: "Daily" } }),
);

// Test case 7.
test("loading, then empty", async () => {
  route.params = { id: "w1" };
  answer(200, { runs: [], next_page: null });
  renderPage(<RunHistory />);
  expect(screen.getByRole("status").textContent).toBe("Loading…");
  expect(
    await screen.findByText("This workflow has not run yet."),
  ).toBeTruthy();
  expect(requests[0].url).toBe(`${serverURL}/workflows/w1/runs?page=1`);
});

test("each run links to its page; the pages link to each other", async () => {
  route.params = { id: "w1" };
  search.params = new URLSearchParams("page=2");
  answer(200, { runs: [run], next_page: 3 });
  renderPage(<RunHistory />);
  const link = await screen.findByRole("link", { name: /^Open: / });
  expect(screen.getByText("Daily · most recent first, 20 a page")).toBeTruthy();
  expect(link.getAttribute("href")).toBe("/runs/r1");
  expect(screen.getByText(/Succeeded/)).toBeTruthy();
  expect(
    screen.getByRole("link", { name: "Previous" }).getAttribute("href"),
  ).toBe("/workflows/w1/runs?page=1");
  expect(screen.getByRole("link", { name: "Next" }).getAttribute("href")).toBe(
    "/workflows/w1/runs?page=3",
  );
  expect(requests[0].url).toBe(`${serverURL}/workflows/w1/runs?page=2`);
});

test("a failed history offers Try again, which asks again", async () => {
  route.params = { id: "w1" };
  problem(500, "internal_error");
  answer(200, { runs: [run], next_page: null });
  renderPage(<RunHistory />);
  fireEvent.click(await screen.findByRole("button", { name: "Try again" }));
  expect(await screen.findByText(/Succeeded/)).toBeTruthy();
  expect(screen.queryByRole("link", { name: "Next" })).toBeNull();
  expect(screen.queryByRole("link", { name: "Previous" })).toBeNull();
  expect(screen.queryByRole("navigation", { name: "Run history" })).toBeNull();
});
