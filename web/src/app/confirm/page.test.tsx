import { screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { answer, problem, renderPage, requests, serverURL } from "../../test/setup";
import Confirm from "./page";

test.each([
  ["confirmed", () => answer(204), "Your account is confirmed."],
  ["already confirmed", () => problem(409, "already_confirmed"), "Your account is already confirmed."],
  ["expired", () => problem(422, "link_expired"), "This link has expired."],
  ["invalid", () => problem(422, "link_invalid"), "This link is not valid."],
])("%s: posts the token once and drops it from the address", async (_, next, text) => {
  next();
  window.history.replaceState(null, "", "/confirm?token=c2f1e8");
  renderPage(<Confirm />); // in StrictMode, which runs the effect twice
  expect(await screen.findByText(new RegExp(text))).toBeDefined();
  expect(requests).toHaveLength(1);
  expect(requests[0].method).toBe("POST");
  expect(requests[0].url).toBe(`${serverURL}/account/confirm`);
  expect(await requests[0].json()).toEqual({ token: "c2f1e8" });
  expect(window.location.href).not.toContain("c2f1e8");
  if (text.startsWith("Your account")) expect(screen.getByRole("link", { name: "Sign in" }).getAttribute("href")).toBe("/sign-in");
  if (text.startsWith("This link has expired")) expect(screen.getByRole("button", { name: "Send a new link" })).toBeDefined();
});
