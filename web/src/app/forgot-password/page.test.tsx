import { fireEvent, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { answer, problem, renderPage, requests, serverURL } from "../../test/setup";
import ForgotPassword from "./page";

test.each([
  ["accepted", () => answer(202, { status: "reset_email_sent" })],
  ["failed", () => problem(500, "internal_error")],
])("%s: posts the email, then shows the same message", async (_, next) => {
  next();
  renderPage(<ForgotPassword />);
  fireEvent.change(screen.getByLabelText("Email"), { target: { value: "jm@example.com" } });
  fireEvent.click(screen.getByRole("button", { name: "Send a reset link" }));
  expect((await screen.findByRole("status")).textContent).toBe("If an account uses this address, we sent a link. It works for 1 hour.");
  expect(requests).toHaveLength(1);
  expect(requests[0].method).toBe("POST");
  expect(requests[0].url).toBe(`${serverURL}/password-reset`);
  expect(await requests[0].json()).toEqual({ email: "jm@example.com" });
  expect(screen.getByRole("link", { name: "Back to sign in" }).getAttribute("href")).toBe("/sign-in");
});
