import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import Home from "./page";

// Smoke test (AREA-22): the app renders, with its call to action.
test("the landing page renders its name and call to action", () => {
  render(<Home />);
  expect(screen.getByRole("heading", { level: 1, name: "Area" })).toBeDefined();
  expect(screen.getByRole("link", { name: "Try it out today" }).getAttribute("href")).toBe("/login");
});
