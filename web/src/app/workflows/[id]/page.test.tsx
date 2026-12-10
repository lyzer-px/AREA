import { fireEvent, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { toDocument, type MvpForm } from "../../../lib/mvp-form";
import { answer, problem, renderPage, requests, route, serverURL } from "../../../test/setup";
import EditWorkflow from "./page";

const form: MvpForm = { name: "Saturday ping", value: "1", unit: "days", timeZone: "Europe/Paris", firstText: "Hi", key: "weekday", operator: "is", compareTo: "saturday", secondText: "Weekend!" };
const view = { id: "w1", name: "Saturday ping", status: "complete", enabled: true, missing: [], errors: [], updated_at: "2026-12-10T10:00:00Z" };

test("loads the workflow into the form; saving puts it back", async () => {
  route.params = { id: "w1" };
  answer(200, { workflow: { ...view, definition: toDocument(form) } });
  answer(200, { workflow: view });
  renderPage(<EditWorkflow />);
  expect(screen.getByRole("status").textContent).toBe("Loading…");
  expect(((await screen.findByLabelText("Time zone")) as HTMLSelectElement).value).toBe("Europe/Paris");
  expect((screen.getByLabelText("Value") as HTMLInputElement).value).toBe("saturday");
  expect((screen.getByRole("checkbox", { name: "On" }) as HTMLInputElement).checked).toBe(true);
  expect((screen.getByRole("button", { name: "Run now" }) as HTMLButtonElement).disabled).toBe(false);
  fireEvent.click(screen.getByRole("button", { name: "Save" }));
  await screen.findByText("Status: complete");
  expect(requests[0].url).toBe(`${serverURL}/workflows/w1`);
  expect(requests[1].method).toBe("PUT");
  expect(await requests[1].json()).toEqual(toDocument(form));
});

// Test case 2.
test("a workflow made elsewhere is read-only: no form, no Save", async () => {
  route.params = { id: "w1" };
  const doc = toDocument(form);
  doc.connections?.push({ from: "check", output: "else", to: "first_message" });
  answer(200, { workflow: { ...view, definition: doc } });
  renderPage(<EditWorkflow />);
  expect(await screen.findByText(/This workflow was made outside this page and cannot be edited here/)).toBeTruthy();
  expect(screen.queryByRole("button", { name: "Save" })).toBeNull();
});

// Test case 7.
test("a failed load offers Try again, which asks again; not found says so", async () => {
  route.params = { id: "w1" };
  problem(404, "not_found");
  answer(200, { workflow: { ...view, definition: toDocument(form) } });
  renderPage(<EditWorkflow />);
  expect((await screen.findByRole("alert")).textContent).toContain("Not found. It may have been deleted.");
  fireEvent.click(screen.getByRole("button", { name: "Try again" }));
  expect(await screen.findByLabelText("Name")).toBeTruthy();
  expect(requests).toHaveLength(2);
});
