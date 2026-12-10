import { fireEvent, screen, within } from "@testing-library/react";
import { expect, test } from "vitest";
import { answer, problem, renderPage, requests, router, serverURL } from "../../../test/setup";
import NewWorkflow from "./page";

const saved = { id: "w1", name: "Saturday ping", enabled: false, updated_at: "2026-12-10T10:00:00Z" };

function fill() {
  fireEvent.change(screen.getByLabelText("Name"), { target: { value: "Saturday ping" } });
  fireEvent.change(screen.getByLabelText("Every"), { target: { value: "1" } });
  fireEvent.change(screen.getByLabelText("First message"), { target: { value: "It is {{ clock.time }}" } });
  fireEvent.change(screen.getByLabelText("Value"), { target: { value: "saturday" } });
}

function fieldset(legend: string, index = 0) {
  return within(screen.getAllByRole("group", { name: legend })[index]);
}

// Test case 4.
test("the time zone is the browser's, and the value goes away for is empty", () => {
  renderPage(<NewWorkflow />);
  expect((screen.getByLabelText("Time zone") as HTMLSelectElement).value).toBe(Intl.DateTimeFormat().resolvedOptions().timeZone);
  expect(screen.getByLabelText("Value")).toBeTruthy();
  fireEvent.change(screen.getByLabelText("Comparison"), { target: { value: "is_empty" } });
  expect(screen.queryByLabelText("Value")).toBeNull();
  expect(screen.getByText(/\{\{ first_message\.message_id \}\}/)).toBeTruthy();
});

// Test case 3.
test("a draft: Connect Discord, Required next to the empty second message, and the address of the saved workflow", async () => {
  answer(201, { workflow: { ...saved, status: "draft", missing: [{ service: "discord", reason: "not connected" }, { node: "second_message", field: "text" }], errors: [] } });
  renderPage(<NewWorkflow />);
  fill();
  fireEvent.click(screen.getByRole("button", { name: "Save" }));
  expect((await screen.findByRole("link", { name: "Connect Discord" })).getAttribute("href")).toBe("/services");
  expect(screen.getByRole("status").textContent).toContain("Status: draft");
  expect(screen.getByLabelText("Second message").getAttribute("aria-invalid")).toBe("true");
  expect(fieldset("Then send to Discord", 1).getByRole("alert").textContent).toBe("Required.");
  expect(router.replace).toHaveBeenCalledWith("/workflows/w1");

  expect(requests[0].method).toBe("POST");
  expect(requests[0].url).toBe(`${serverURL}/workflows`);
  const body = await requests[0].json();
  expect(body.nodes[0].fields.value).toBe(1);
  expect(body.nodes[1].fields.text).toBe("It is {{ clock.time }}"); // sent as typed
  expect(body.nodes[2].tests).toEqual([{ value: "{{ clock.weekday }}", operator: "is", compare_to: "saturday" }]);
  expect(screen.getByRole("checkbox", { name: "On" })).toBeTruthy();
  expect((screen.getByRole("button", { name: "Run now" }) as HTMLButtonElement).disabled).toBe(true); // a draft
});

test("invalid: the error on check is shown next to the condition; the next save is a PUT", async () => {
  answer(201, { workflow: { ...saved, status: "invalid", missing: [], errors: [{ error: "unknown_key", node: "check", field: "tests[0].value", key: "clock.titel" }] } });
  answer(200, { workflow: { ...saved, status: "complete", missing: [], errors: [] } });
  renderPage(<NewWorkflow />);
  fill();
  fireEvent.click(screen.getByRole("button", { name: "Save" }));
  expect((await fieldset("If").findByRole("alert")).textContent).toBe("This key does not exist here.");

  fireEvent.click(screen.getByRole("button", { name: "Save" }));
  expect(await screen.findByText("Status: complete")).toBeTruthy();
  expect(fieldset("If").queryByRole("alert")).toBeNull();
  expect(requests[1].method).toBe("PUT");
  expect(requests[1].url).toBe(`${serverURL}/workflows/w1`);
});

test("a document the server cannot read shows its message at the top", async () => {
  problem(422, "invalid_input", [{ location: "body.nodes[0]", message: "unexpected" }]);
  renderPage(<NewWorkflow />);
  fill();
  fireEvent.click(screen.getByRole("button", { name: "Save" }));
  expect((await screen.findByRole("alert")).textContent).toBe("This workflow cannot be read by the server. Reload the page and try again.");
  expect(router.replace).not.toHaveBeenCalled();
});
