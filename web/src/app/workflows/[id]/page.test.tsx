import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { expect, test } from "vitest";
import { details, services } from "../../../test/catalogue";
import { answer, answerAt, problem, renderPage, requests, route, serverURL } from "../../../test/setup";
import EditWorkflow from "./page";

const graph = {
  version: 1,
  name: "Saturday ping",
  nodes: [
    { id: "n1", type: "trigger" as const, service: "timeblock", action: "every", fields: { value: 1, unit: "days", time_zone: "Europe/Paris" } },
    { id: "n2", type: "reaction" as const, service: "discord", reaction: "send_message", fields: { text: "Hi" } },
  ],
  connections: [{ from: "n1", to: "n2" }],
};
const view = { id: "w1", name: "Saturday ping", status: "complete", enabled: true, missing: [], errors: [], updated_at: "2026-12-10T10:00:00Z" };

function catalogue() {
  answerAt("/services", 200, services);
  answerAt("/services/timeblock", 200, details.timeblock);
  answerAt("/services/discord", 200, details.discord);
}

// Test case 2: a saved workflow opens on the canvas, and Save puts the whole graph back.
test("the workflow loads onto the canvas; Save puts the whole graph back", async () => {
  route.params = { id: "w1" };
  catalogue();
  answer(200, { workflow: { ...view, definition: graph } });
  answer(200, { workflow: view });
  renderPage(<EditWorkflow />);

  expect(((await screen.findByLabelText("Name")) as HTMLInputElement).value).toBe("Saturday ping");
  expect(await screen.findByRole("button", { name: "Time block, Every" })).toBeTruthy();
  expect(screen.getByRole("button", { name: "Discord, Send message" })).toBeTruthy();

  fireEvent.click(screen.getByRole("button", { name: "Save" }));
  await waitFor(() => expect(requests.some((r) => r.method === "PUT")).toBe(true));
  const put = requests.find((r) => r.method === "PUT");
  expect(put?.url).toBe(`${serverURL}/workflows/w1`);
  expect(await put?.json()).toEqual(graph);
});

// A workflow the canvas cannot draw whole (a node no connection reaches) is read-only.
test("a workflow the builder cannot draw whole is read-only", async () => {
  route.params = { id: "w1" };
  const odd = { ...graph, nodes: [...graph.nodes, { id: "z", type: "reaction" as const, service: "discord", reaction: "send_message", fields: { text: "x" } }] };
  answer(200, { workflow: { ...view, definition: odd } });
  renderPage(<EditWorkflow />);

  expect(await screen.findByText(/This workflow was made outside this page and cannot be edited here/)).toBeTruthy();
  expect(screen.queryByRole("button", { name: "Save" })).toBeNull();
});

// Test case 7: a failed load offers Try again, which asks again; not found says so.
test("a failed load offers Try again, which asks again", async () => {
  route.params = { id: "w1" };
  problem(404, "not_found");
  answer(200, { workflow: { ...view, definition: graph } });
  catalogue();
  renderPage(<EditWorkflow />);

  expect((await screen.findByRole("alert")).textContent).toContain("Not found. It may have been deleted.");
  fireEvent.click(screen.getByRole("button", { name: "Try again" }));
  expect(await screen.findByLabelText("Name")).toBeTruthy();
  expect(requests.filter((r) => r.url === `${serverURL}/workflows/w1`)).toHaveLength(2);
});

// Leaving with unsaved changes asks first; Stay keeps the page.
test("a link away with unsaved changes asks before leaving", async () => {
  route.params = { id: "w1" };
  catalogue();
  answer(200, { workflow: { ...view, definition: graph } });
  renderPage(<EditWorkflow />);
  fireEvent.change(await screen.findByLabelText("Name"), { target: { value: "Other" } });
  expect(screen.getByText("Unsaved changes")).toBeTruthy();

  fireEvent.click(within(screen.getByRole("navigation", { name: "Breadcrumb" })).getByRole("link", { name: "Workflows" }));
  expect(await screen.findByRole("dialog", { name: "Leave without saving?" })).toBeTruthy();
  fireEvent.click(screen.getByRole("button", { name: "Stay" }));
  expect(screen.queryByRole("dialog")).toBeNull();
});
