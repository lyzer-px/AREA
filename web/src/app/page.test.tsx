import { screen, waitFor } from "@testing-library/react";
import { expect, test } from "vitest";
import { answer, problem, renderPage, router } from "../test/setup";
import Home from "./page";

// A visitor (no session) sees the landing page and the way in; no 401 sends them to sign in.
test("a visitor sees the landing page and the way in", async () => {
  problem(401, "not_signed_in");
  renderPage(<Home />);
  expect(await screen.findByRole("heading", { level: 1, name: "Your services react the moment something happens." })).toBeTruthy();
  expect(screen.getAllByRole("link", { name: "Get started" })[0].getAttribute("href")).toBe("/register");
  expect(screen.getAllByRole("link", { name: "Sign in" })[0].getAttribute("href")).toBe("/sign-in");
  expect(router.replace).not.toHaveBeenCalled();
});

// A signed-in user goes on to the workflows.
test("a signed-in user is sent to the workflows", async () => {
  answer(200, { workflows: [] });
  renderPage(<Home />);
  await waitFor(() => expect(router.replace).toHaveBeenCalledWith("/workflows"));
});
