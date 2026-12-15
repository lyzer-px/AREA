import { fireEvent, screen, waitFor } from "@testing-library/react";
import { expect, test } from "vitest";
import { details, services } from "../../../test/catalogue";
import { answer, answerAt, renderPage, requests, router, serverURL } from "../../../test/setup";
import NewWorkflow from "./page";

const saved = { id: "w1", name: "", enabled: false, updated_at: "2026-12-10T10:00:00Z" };

function catalogue() {
  answerAt("/services", 200, services);
  answerAt("/services/timeblock", 200, details.timeblock);
  answerAt("/services/discord", 200, details.discord);
}

// Adds Every as the trigger, then Send message after it, with its text.
async function buildPing() {
  // The trigger picker is open on an empty workflow.
  fireEvent.click(await screen.findByRole("button", { name: /^Every/ }));
  // The time zone starts at the browser's.
  expect((screen.getByLabelText("time_zone") as HTMLInputElement).value).toBe(Intl.DateTimeFormat().resolvedOptions().timeZone);
  // The + opens a menu: a reaction, or the condition.
  fireEvent.click(screen.getByRole("button", { name: "Add a node" }));
  fireEvent.click(screen.getByRole("button", { name: /^Add a reaction/ }));
  fireEvent.click(await screen.findByRole("button", { name: /^Send message/ }));
  fireEvent.change(screen.getByLabelText("text"), { target: { value: "Hi" } });
}

// Test case 1: a new workflow starts with a trigger, and Save posts the whole of it.
test("a new workflow starts with a trigger; Save posts the whole workflow", async () => {
  catalogue();
  answer(201, { workflow: { ...saved, status: "complete", missing: [], errors: [] } });
  renderPage(<NewWorkflow />);
  expect(await screen.findByText("Every workflow starts with one: an Action of a service, or a time block.")).toBeTruthy();

  await buildPing();
  expect(screen.getByRole("button", { name: "Time block, Every" })).toBeTruthy();
  expect(screen.getByRole("button", { name: "Discord, Send message" })).toBeTruthy();

  fireEvent.click(screen.getByRole("button", { name: "Save" }));
  await waitFor(() => expect(router.replace).toHaveBeenCalledWith("/workflows/w1"));
  const post = requests.find((r) => r.method === "POST");
  expect(post?.url).toBe(`${serverURL}/workflows`);
  expect(await post?.json()).toEqual({
    version: 1,
    name: "",
    nodes: [
      { id: "n1", type: "trigger", service: "timeblock", action: "every", fields: { time_zone: Intl.DateTimeFormat().resolvedOptions().timeZone } },
      { id: "n2", type: "reaction", service: "discord", reaction: "send_message", fields: { text: "Hi" } },
    ],
    connections: [{ from: "n1", to: "n2" }],
  });
});

// Test case 3: a draft says what is missing, with a Connect link and the required field at its node.
test("a draft shows the service to connect and the required field at its node", async () => {
  catalogue();
  answer(201, {
    workflow: { ...saved, status: "draft", missing: [{ service: "discord", reason: "not connected" }, { node: "n1", field: "value" }], errors: [] },
  });
  renderPage(<NewWorkflow />);
  await buildPing();
  fireEvent.click(screen.getByRole("button", { name: "Save" }));

  expect((await screen.findByRole("link", { name: "Connect Discord" })).getAttribute("href")).toBe("/services");
  expect(screen.getByText("Time block · value: Required.")).toBeTruthy();
  expect(screen.getByRole("button", { name: "Time block, Every, Problems" })).toBeTruthy();
});
