import { describe, expect, test } from "vitest";
import { addCondition, addStep, earlier, emptyModel, fromGraph, layout, nextId, removeNode, toGraph, truncateAt, type Model, type Step } from "./builder";

const step = (id: string, service = "discord", op = "send_message", fields = {}): Step => ({ id, service, op, fields, continueOnFailure: false });
const trigger = step("n1", "timeblock", "every", { value: 1, unit: "days" });

// trigger n1 → n2 → condition n3, with then n4 and else n5.
function full(): Model {
  return {
    name: "Ping",
    trigger,
    chain: [step("n2", "discord", "send_message", { text: "Hi" })],
    condition: { id: "n3", match: "any", tests: [{ value: "{{ n1.weekday }}", operator: "is", compare_to: "saturday" }], then: [step("n4")], else: [step("n5")] },
  };
}

describe("the document", () => {
  test("the line and both branches become connections; a branch's first one carries its output", () => {
    expect(toGraph(full()).connections).toEqual([
      { from: "n1", to: "n2" },
      { from: "n2", to: "n3" },
      { from: "n3", output: "then", to: "n4" },
      { from: "n3", output: "else", to: "n5" },
    ]);
  });

  test("a field nobody filled in is left out, so the server sees it as missing", () => {
    const g = toGraph({ ...emptyModel("x"), trigger: step("n1", "timeblock", "every", { value: "", unit: "days", list: [""] }) });
    expect(g.nodes?.[0].fields).toEqual({ unit: "days" });
  });

  test("the document reads back as the same model", () => {
    expect(fromGraph(toGraph(full()))).toEqual(full());
  });

  test("a document the builder cannot draw whole gives null", () => {
    const g = toGraph(full());
    const twoTriggers = { ...g, nodes: [...(g.nodes ?? []), { id: "x", type: "trigger" as const, service: "timeblock", action: "every" }] };
    const orphan = { ...g, nodes: [...(g.nodes ?? []), { id: "z", type: "reaction" as const, service: "discord", reaction: "send_message" }] };
    const forked = { ...g, connections: [...(g.connections ?? []), { from: "n2", to: "n5" }] };
    const rejoined = { ...g, connections: [...(g.connections ?? []), { from: "n4", to: "n5" }] };
    expect(fromGraph(twoTriggers)).toBeNull();
    expect(fromGraph(orphan)).toBeNull();
    expect(fromGraph(forked)).toBeNull();
    expect(fromGraph(rejoined)).toBeNull();
  });
});

describe("the canvas", () => {
  test("the then branch goes above the line and the else branch below it", () => {
    const { nodes, slots } = layout(full());
    expect(nodes.find((n) => n.id === "n3")).toEqual({ id: "n3", kind: "condition", col: 2, row: 0 });
    expect(nodes.find((n) => n.id === "n4")).toEqual({ id: "n4", kind: "reaction", col: 3, row: -1 });
    expect(nodes.find((n) => n.id === "n5")).toEqual({ id: "n5", kind: "reaction", col: 3, row: 1 });
    expect(slots).toEqual([
      { line: "then", from: "n4", col: 4, row: -1 },
      { line: "else", from: "n5", col: 4, row: 1 },
    ]);
  });

  test("an empty branch has its slot right after the condition", () => {
    const m = { ...full(), condition: { ...full().condition!, then: [], else: [] } };
    expect(layout(m).slots).toEqual([
      { line: "then", from: "n3", col: 3, row: -1 },
      { line: "else", from: "n3", col: 3, row: 1 },
    ]);
  });

  test("without a trigger, the only slot is the trigger's", () => {
    expect(layout(emptyModel())).toEqual({ nodes: [], links: [], slots: [{ line: "trigger", col: 0, row: 0 }] });
  });
});

describe("editing", () => {
  test("a node can use only the keys of the nodes before it on its path", () => {
    expect(earlier(full(), "n5").map((s) => s.id)).toEqual(["n1", "n2"]);
    expect(earlier(full(), "n3").map((s) => s.id)).toEqual(["n1", "n2"]);
    expect(earlier(full(), "n2").map((s) => s.id)).toEqual(["n1"]);
    expect(earlier(full(), "n1")).toEqual([]);
  });

  test("ids are new", () => {
    expect(nextId(full())).toBe("n6");
    expect(nextId(emptyModel())).toBe("n1");
  });

  test("a condition goes only after a trigger, once", () => {
    expect(addCondition(emptyModel(), "n1").condition).toBeNull();
    const once = addCondition({ ...emptyModel(), trigger }, "n2");
    expect(once.condition?.tests).toEqual([{ value: "", operator: "is" }]);
    expect(addCondition(once, "n9").condition?.id).toBe("n2");
  });

  test("a step goes to the end of its line", () => {
    expect(addStep(full(), "then", step("n9")).condition?.then.map((s) => s.id)).toEqual(["n4", "n9"]);
    expect(addStep(emptyModel(), "main", step("n9")).chain).toEqual([]);
  });

  test("the trigger is changed, not removed; a condition takes its branches with it", () => {
    expect(removeNode(full(), "n1").trigger).toEqual(trigger);
    const without = removeNode(full(), "n3");
    expect(without.condition).toBeNull();
    expect(without.chain.map((s) => s.id)).toEqual(["n2"]);
    expect(removeNode(full(), "n2").chain).toEqual([]);
  });

  test("cutting the link into a node drops it and everything after it on its segment", () => {
    const atChain = truncateAt(full(), "n2"); // a chain node takes the condition with it
    expect(atChain.chain).toEqual([]);
    expect(atChain.condition).toBeNull();
    const atThen = truncateAt(full(), "n4");
    expect(atThen.condition?.then).toEqual([]);
    expect(atThen.condition?.else.map((s) => s.id)).toEqual(["n5"]);
    expect(truncateAt(full(), "n3").condition).toBeNull();
    expect(truncateAt(full(), "n1").trigger).toEqual(trigger); // the trigger has no incoming link
  });
});
