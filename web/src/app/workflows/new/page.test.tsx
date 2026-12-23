import { createEvent, fireEvent, screen, waitFor } from "@testing-library/react";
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
  expect((screen.getByLabelText(/^Time zone/) as HTMLInputElement).value).toBe(Intl.DateTimeFormat().resolvedOptions().timeZone);
  // The + after the trigger opens the picker: the condition, or a reaction.
  fireEvent.click(screen.getByRole("button", { name: "Add a node here" }));
  fireEvent.click(await screen.findByRole("button", { name: /^Send message/ }));
  fireEvent.change(screen.getByLabelText(/^Text/), { target: { value: "Hi" } });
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
  expect(screen.getByText(/› Value is empty$/)).toBeTruthy();
  expect(screen.getByRole("button", { name: "Time block, Value is empty" })).toBeTruthy();
});

const pick = async (place: string, item: RegExp) => {
  fireEvent.click(screen.getByRole("button", { name: place }));
  fireEvent.click(await screen.findByRole("button", { name: item }));
};
const every = "Time block · Every";
const aCondition = /^Condition ?then and else/; // in the picker, not the nodes on the canvas

// AREA-316: two parallel branches, one with an if in an if, built with buttons only (no mouse drag), then saved.
test("parallel branches and a condition in a condition are built and saved", async () => {
  catalogue();
  answer(201, { workflow: { ...saved, status: "complete", missing: [], errors: [] } });
  renderPage(<NewWorkflow />);
  await buildPing(); // n1 → n2
  await pick(`Add a parallel branch after ${every}`, aCondition); // n3
  await pick("Add a node after Condition · all tests pass (then)", aCondition); // n4
  expect(screen.getAllByRole("button", { name: "Condition, all tests pass" })).toHaveLength(2);

  fireEvent.click(screen.getByRole("button", { name: "Save" }));
  await waitFor(() => expect(requests.some((r) => r.method === "POST")).toBe(true));
  expect((await requests.find((r) => r.method === "POST")?.json()).connections).toEqual([
    { from: "n1", to: "n2" },
    { from: "n1", to: "n3" },
    { from: "n3", to: "n4", output: "then" },
  ]);
});

// The data of the other branch is not offered; removing a condition takes its branches, and undo brings them back.
test("a branch sees only its own path, and undo restores a removed condition with its branches", async () => {
  catalogue();
  renderPage(<NewWorkflow />);
  await buildPing();
  await pick(`Add a parallel branch after ${every}`, aCondition);
  expect(screen.getByRole("button", { name: /^n1\.time/ })).toBeTruthy();
  expect(screen.queryByRole("button", { name: /^n2\./ })).toBeNull();
  await pick("Add a node after Condition · all tests pass (else)", /^Send message/);
  expect(screen.getAllByRole("button", { name: "Discord, Send message" })).toHaveLength(2);

  fireEvent.click(screen.getByRole("button", { name: "Condition, all tests pass" }));
  fireEvent.click(screen.getByRole("button", { name: "Remove this node" }));
  fireEvent.click(await screen.findByRole("button", { name: "Remove" }));
  expect(screen.getAllByRole("button", { name: "Discord, Send message" })).toHaveLength(1);
  fireEvent.keyDown(document.body, { key: "z", ctrlKey: true });
  expect(screen.getAllByRole("button", { name: "Discord, Send message" })).toHaveLength(2);
  expect(screen.getByRole("button", { name: "Condition, all tests pass" })).toBeTruthy();
});

// A link pulled from a port onto a node of another branch is red, then refused; onto an empty place it adds a node.
test("a link that would join two branches is refused", async () => {
  catalogue();
  const { container } = renderPage(<NewWorkflow />);
  await buildPing();
  await pick(`Add a parallel branch after ${every}`, /^Send message/);
  fireEvent.click(screen.getByRole("button", { name: "Back to the canvas" }));
  const canvas = container.querySelector(".canvas-scroll")!;
  const [first, second] = screen.getAllByRole("button", { name: "Discord, Send message" });
  const at = { clientX: parseInt(second.style.left) + 40, clientY: parseInt(second.style.top) + 40 };

  fireEvent.pointerDown(first.querySelector('[data-port="out"]')!, { button: 0, clientX: 0, clientY: 0 });
  fireEvent.pointerMove(canvas, at);
  expect(container.querySelector(".link-refused")).toBeTruthy();
  fireEvent.pointerUp(canvas, at);
  expect(await screen.findByText(/^Link refused/)).toBeTruthy();
  expect(container.querySelector(".link-refused")).toBeNull();
  expect(container.querySelectorAll(".link:not(.link-slot)")).toHaveLength(2);

  fireEvent.pointerDown(first.querySelector('[data-port="out"]')!, { button: 0, clientX: 0, clientY: 0 });
  fireEvent.pointerMove(canvas, { clientX: 2000, clientY: 2000 });
  fireEvent.pointerUp(canvas, { clientX: 2000, clientY: 2000 });
  expect(await screen.findByRole("heading", { name: "Add a reaction" })).toBeTruthy();
});

// Holds a block of the picker over a point of the canvas, then drops it there. jsdom's drag events carry no position.
function dragTo(canvas: Element, item: HTMLElement, x: number, y: number) {
  const data = new Map<string, string>();
  const dataTransfer = { setData: (k: string, v: string) => data.set(k, v), getData: (k: string) => data.get(k) ?? "", setDragImage: () => {}, get types() { return [...data.keys()]; } };
  const send = (on: Element, type: "dragStart" | "dragOver" | "drop" | "dragEnd") => {
    const e = createEvent[type](on, { dataTransfer });
    Object.defineProperties(e, { clientX: { value: x }, clientY: { value: y } });
    fireEvent(on, e);
  };
  send(item, "dragStart");
  send(canvas, "dragOver");
  const says = canvas.querySelector(".drop-label")?.textContent;
  send(canvas, "drop");
  send(item, "dragEnd");
  return says;
}

// Blocks are dragged one after another, with no click: the picker stays, and each links to the block it is dropped on
// or, on an empty place, to the nearest one.
test("blocks dropped on the canvas link to the block they land on, or to the nearest", async () => {
  catalogue();
  answer(201, { workflow: { ...saved, status: "draft", missing: [], errors: [] } });
  const { container } = renderPage(<NewWorkflow />);
  const every = await screen.findByRole("button", { name: /^Every/ });
  const canvas = container.querySelector(".canvas-scroll")!;
  const item = (name: RegExp) => screen.getByRole("button", { name });
  const over = (id: string, dy = 0) => {
    const el = container.querySelector<HTMLElement>(`[data-node="${id}"]`)!;
    return [parseInt(el.style.left) + 40, parseInt(el.style.top) + 40 + dy] as const;
  };

  dragTo(canvas, every, 500, 500); // anywhere: the trigger
  expect(screen.queryByRole("dialog")).toBeNull(); // a drop does not open the block
  expect(dragTo(canvas, item(/^Send message/), 600, 330)).toBe("After Time block"); // n2, on an empty place
  expect(dragTo(canvas, item(/^Send message/), ...over("n1"))).toBe("New branch after Time block"); // n3
  expect(dragTo(canvas, item(aCondition), ...over("n1"))).toBe("New branch after Time block"); // n4
  expect(dragTo(canvas, item(/^Send message/), ...over("n4", 30))).toBe("After Condition (else)"); // n5
  expect(dragTo(canvas, item(aCondition), ...over("n4", -30))).toBe("After Condition (then)"); // n6

  fireEvent.click(screen.getByRole("button", { name: "Save" }));
  await waitFor(() => expect(requests.some((r) => r.method === "POST")).toBe(true));
  expect((await requests.find((r) => r.method === "POST")?.json()).connections).toEqual([
    { from: "n1", to: "n2" },
    { from: "n1", to: "n3" },
    { from: "n1", to: "n4" },
    { from: "n4", to: "n5", output: "else" },
    { from: "n4", to: "n6", output: "then" },
  ]);
});

// A block already on the canvas, dragged onto another, becomes a branch of it.
test("a block dragged onto another one branches from it", async () => {
  catalogue();
  const { container } = renderPage(<NewWorkflow />);
  await buildPing(); // n1 → n2
  fireEvent.click(screen.getByRole("button", { name: "Back to the canvas" }));
  const canvas = container.querySelector(".canvas-scroll")!;
  fireEvent.click(screen.getByRole("button", { name: /^Send message/ })); // n3, after n2: where the last one went
  fireEvent.click(screen.getByRole("button", { name: "Back to the canvas" }));
  const at = (id: string) => {
    const el = container.querySelector<HTMLElement>(`[data-node="${id}"]`)!;
    return { clientX: parseInt(el.style.left) + 40, clientY: parseInt(el.style.top) + 40 };
  };
  expect(at("n3").clientX).toBeGreaterThan(at("n2").clientX);

  fireEvent.pointerDown(container.querySelector('[data-node="n3"]')!, { button: 0, ...at("n3") });
  fireEvent.pointerMove(canvas, at("n1"));
  expect(container.querySelector(".drop-label")?.textContent).toBe("New branch after Time block");
  fireEvent.pointerUp(canvas, at("n1"));
  expect(at("n3").clientY).toBeGreaterThan(at("n2").clientY); // below n2, both after n1
  expect(container.querySelector(".drop-label")).toBeNull();
});
