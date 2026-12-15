import { fireEvent, screen } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";
import { renderPage } from "../test/setup";
import ThemeSwitch from "./theme-switch";

afterEach(() => {
  delete document.documentElement.dataset.theme;
  document.cookie = "area_theme=; path=/; max-age=0";
});

// The toggle turns dark on and off, applies it to the page at once, and keeps the choice in a cookie.
test("the sun and moon toggle switches the page between light and dark", () => {
  renderPage(<ThemeSwitch />);
  const toggle = screen.getByRole("switch", { name: "Dark theme" });
  expect(toggle.getAttribute("aria-checked")).toBe("false");

  fireEvent.click(toggle);
  expect(document.documentElement.dataset.theme).toBe("dark");
  expect(document.cookie).toContain("area_theme=dark");
  expect(toggle.getAttribute("aria-checked")).toBe("true");

  fireEvent.click(toggle);
  expect(document.documentElement.dataset.theme).toBe("light");
  expect(toggle.getAttribute("aria-checked")).toBe("false");
});
