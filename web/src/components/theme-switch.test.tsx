import { fireEvent, screen } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";
import { renderPage } from "../test/setup";
import ThemeSwitch from "./theme-switch";

afterEach(() => {
  delete document.documentElement.dataset.theme;
  document.cookie = "area_theme=; path=/; max-age=0";
});

// The choice applies to the page at once, and is kept on the device for the next visit.
test("choosing dark sets the page's theme and keeps the choice in a cookie", () => {
  renderPage(<ThemeSwitch />);
  const select = screen.getByRole("combobox", { name: "Theme" }) as HTMLSelectElement;
  expect(select.value).toBe("system");

  fireEvent.change(select, { target: { value: "dark" } });
  expect(document.documentElement.dataset.theme).toBe("dark");
  expect(document.cookie).toContain("area_theme=dark");

  fireEvent.change(select, { target: { value: "system" } });
  expect(document.documentElement.dataset.theme).toBeUndefined();
});
