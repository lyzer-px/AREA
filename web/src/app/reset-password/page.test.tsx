import { fireEvent, screen, waitFor } from "@testing-library/react";
import { expect, test } from "vitest";
import { answer, problem, renderPage, requests, router, serverURL } from "../../test/setup";
import ResetPassword from "./page";

async function open(token = "r7d0b2") {
  window.history.replaceState(null, "", token ? `/reset-password?token=${token}` : "/reset-password");
  renderPage(<ResetPassword />); // in StrictMode, which runs the effect twice
}

async function submit(password = "correct horse battery staple") {
  fireEvent.change(await screen.findByLabelText("New password"), { target: { value: password } });
  fireEvent.click(screen.getByRole("button", { name: "Change password" }));
}

test("posts the token with the new password, drops it from the address, then goes to sign-in", async () => {
  answer(204);
  await open();
  await submit();
  await waitFor(() => expect(router.push).toHaveBeenCalledWith("/sign-in?password_changed=1"));
  expect(window.location.href).not.toContain("r7d0b2");
  expect(requests).toHaveLength(1);
  expect(requests[0].method).toBe("POST");
  expect(requests[0].url).toBe(`${serverURL}/password-reset/confirm`);
  expect(await requests[0].json()).toEqual({ token: "r7d0b2", new_password: "correct horse battery staple" });
});

test("a broken rule shows next to the field, and the form stays", async () => {
  problem(422, "invalid_input", [{ location: "body.new_password", message: "too_common" }]);
  await open();
  await submit("password1234");
  expect((await screen.findByRole("alert")).textContent).toBe("Too common: choose a less obvious password");
  expect(screen.getByLabelText("New password").getAttribute("aria-invalid")).toBe("true");
  expect(screen.getByRole("button", { name: "Change password" })).toBeDefined();
});

test.each([
  ["link_expired", "This link has expired or was already used."],
  ["link_invalid", "This link is not valid."],
])("%s: says so, with a link to ask for a new one", async (code, text) => {
  problem(422, code);
  await open();
  await submit();
  expect((await screen.findByRole("alert")).textContent).toContain(text);
  expect(screen.getByRole("link", { name: "Ask for a new one" }).getAttribute("href")).toBe("/forgot-password");
  expect(screen.queryByLabelText("New password")).toBeNull();
});

test("no token: the link is not valid, and nothing is sent", async () => {
  await open("");
  expect((await screen.findByRole("alert")).textContent).toContain("This link is not valid.");
  expect(requests).toHaveLength(0);
});
