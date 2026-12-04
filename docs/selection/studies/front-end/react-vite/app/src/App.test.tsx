import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import App from "./App";

test("the page shows its text", () => {
  render(<App />);
  expect(screen.getByRole("heading", { name: "AREA" })).toBeDefined();
  expect(screen.getByText("Hello from React and Vite.")).toBeDefined();
});
