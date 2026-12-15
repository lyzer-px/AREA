import { fireEvent, screen, waitFor } from "@testing-library/react";
import { expect, test } from "vitest";
import { answer, problem, renderPage, requests, router } from "../../test/setup";
import Register from "./page";

function submit() {
  fireEvent.change(screen.getByLabelText("Username"), { target: { value: "jmk" } });
  fireEvent.change(screen.getByLabelText("Email"), { target: { value: "jm@example.com" } });
  fireEvent.change(screen.getByLabelText("Password"), { target: { value: "jmk-password" } });
  fireEvent.click(screen.getByRole("button", { name: "Create account" }));
}

const describedBy = (label: string) => screen.getByLabelText(label).getAttribute("aria-describedby") ?? "";

test("the rules show before typing", () => {
  renderPage(<Register />);
  expect(document.getElementById(describedBy("Username"))?.textContent).toContain("3 to 30 characters");
  expect(document.getElementById(describedBy("Password"))?.textContent).toContain("At least 12 characters");
});

test("each wrong field shows its reason next to it", async () => {
  problem(422, "invalid_input", [
    { location: "body.username", message: "bad_characters" },
    { location: "body.password", message: "contains_username" },
  ]);
  renderPage(<Register />);
  submit();
  await waitFor(() => expect(screen.getAllByRole("alert")).toHaveLength(2));
  expect(document.getElementById("username-error")?.textContent).toBe("Use only letters, digits, _, . and -.");
  expect(document.getElementById("password-error")?.textContent).toBe("Must not contain your username.");
  expect(describedBy("Password")).toContain("password-error");
  expect(screen.getByLabelText("Email").getAttribute("aria-invalid")).toBeNull();
});

test("a taken username is shown next to it", async () => {
  problem(409, "username_taken");
  renderPage(<Register />);
  submit();
  expect((await screen.findByRole("alert")).id).toBe("username-error");
  expect(screen.getByRole("alert").textContent).toBe("This username is taken");
});

test("a 202 goes to check your email", async () => {
  answer(202, { status: "confirmation_sent" });
  renderPage(<Register />);
  submit();
  await waitFor(() => expect(router.push).toHaveBeenCalledWith("/check-email?email=jm%40example.com"));
  expect(await requests[0].json()).toEqual({ username: "jmk", email: "jm@example.com", password: "jmk-password" });
});
