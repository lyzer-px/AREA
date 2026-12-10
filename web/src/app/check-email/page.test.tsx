import { fireEvent, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { answer, problem, renderPage, requests, serverURL } from "../../test/setup";
import CheckEmail from "./page";

const sent = "If this address has an account waiting for confirmation, a new link is on its way.";

test.each([
  ["accepted", () => answer(202, { status: "confirmation_sent" })],
  ["refused", () => problem(429, "too_many_requests")],
])("the same message when the API %s", async (_, next) => {
  next();
  renderPage(<CheckEmail />);
  expect(screen.getByText(/It works for 24 hours/)).toBeDefined();
  fireEvent.change(screen.getByLabelText("Email"), { target: { value: "jm@example.com" } });
  fireEvent.click(screen.getByRole("button", { name: "Send a new link" }));
  expect((await screen.findByRole("status")).textContent).toBe(sent);
  expect(requests[0].url).toBe(`${serverURL}/account/confirm/resend`);
  expect(await requests[0].json()).toEqual({ email: "jm@example.com" });
});
