import { fireEvent, screen, waitFor } from "@testing-library/react";
import { expect, test } from "vitest";
import { answer, later, problem, renderPage, requests, router, search, serverURL } from "../../test/setup";
import SignIn from "./page";

function submit(username = "jmk", password = "correct horse battery staple") {
  fireEvent.change(screen.getByLabelText("Username or email"), { target: { value: username } });
  fireEvent.change(screen.getByLabelText("Password"), { target: { value: password } });
  fireEvent.click(screen.getByRole("button", { name: "Sign in" }));
}

test("signs in as the web client, then goes to the workflows", async () => {
  answer(201, { user: {} });
  renderPage(<SignIn />);
  submit();
  await waitFor(() => expect(router.push).toHaveBeenCalledWith("/workflows"));
  expect(requests).toHaveLength(1);
  expect(requests[0].method).toBe("POST");
  expect(requests[0].url).toBe(`${serverURL}/sessions`);
  expect(requests[0].credentials).toBe("include");
  expect(await requests[0].json()).toEqual({ username: "jmk", password: "correct horse battery staple", client: "web" });
});

test("an email signs in as typed, like a username", async () => {
  answer(201, { user: {} });
  renderPage(<SignIn />);
  submit("jm@example.com");
  await waitFor(() => expect(router.push).toHaveBeenCalledWith("/workflows"));
  expect(await requests[0].json()).toEqual({ username: "jm@example.com", password: "correct horse battery staple", client: "web" });
});

test.each([
  [401, "wrong_credentials", {}, "Wrong username or password."],
  [429, "too_many_attempts", { "Retry-After": "600" }, "Too many attempts. Try again in 10 minutes."],
  [403, "account_not_confirmed", {}, "Your account is not confirmed yet."],
  [403, "account_unavailable", {}, "This account is not available."],
])("a %i %s shows its message", async (status, code, headers, text) => {
  problem(status, code, undefined, headers);
  renderPage(<SignIn />);
  submit();
  const alert = await screen.findByRole("alert");
  expect(alert.textContent).toContain(text);
  expect(alert.textContent).not.toContain("not for the user");
  expect(router.replace).not.toHaveBeenCalled(); // a wrong password is not a lost session
  if (code === "account_not_confirmed") expect(screen.getByRole("link", { name: "Send a new link" }).getAttribute("href")).toBe("/check-email");
});

test("the button is locked while the request runs", async () => {
  const send = later(500);
  renderPage(<SignIn />);
  submit();
  expect(((await screen.findByRole("button", { name: "Signing in…" })) as HTMLButtonElement).disabled).toBe(true);
  send();
  await screen.findByRole("alert");
});

test("Google sign-in leaves for the API, and its refusal is shown once", () => {
  search.params = new URLSearchParams("error=account_unavailable");
  window.history.replaceState(null, "", "/sign-in?error=account_unavailable");
  renderPage(<SignIn />);
  expect(screen.getByRole("link", { name: "Sign in with Google" }).getAttribute("href")).toBe(`${serverURL}/auth/google`);
  expect(screen.getByRole("alert").textContent).toBe("This account is not available.");
  expect(window.location.search).toBe("");
});

test("links to the forgotten password page, and says once that the password was changed", () => {
  search.params = new URLSearchParams("password_changed=1");
  window.history.replaceState(null, "", "/sign-in?password_changed=1");
  renderPage(<SignIn />);
  expect(screen.getByRole("link", { name: "Forgot password?" }).getAttribute("href")).toBe("/forgot-password");
  expect(screen.getByRole("status").textContent).toBe("Your password was changed. Sign in with the new one.");
  expect(window.location.search).toBe("");
});
