import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import Home from "./page";

test("the page shows its text", () => {
  render(<Home />);
  expect(screen.getByRole("heading", { name: "AREA" })).toBeDefined();
  expect(screen.getByText("Hello from Next.js.")).toBeDefined();
});
