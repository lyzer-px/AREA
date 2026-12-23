import { describe, expect, test } from "vitest";
import { addNode, after, emptyModel, endPlace, fromGraph, layout, moveNode, newCondition, nextId, nodeOf, pathTo, removeNode, toGraph, triggerOf, truncateAt, type Condition, type Graph, type Model, type Output, type Step } from "./builder";

const step = (id: string, from?: string, output?: Output, fields = {}): Step => ({ id, kind: "reaction", service: "discord", op: "send_message", fields, continueOnFailure: false, from, output });
const condition = (id: string, from: string, output?: Output): Condition => ({ ...newCondition(id), from, output });
const trigger: Step = { id: "n1", kind: "trigger", service: "timeblock", op: "every", fields: { value: 1, unit: "days" }, continueOnFailure: false };
const model = (...nodes: Model["nodes"]): Model => ({ name: "Ping", nodes: [trigger, ...nodes] });
const ids = (list: { id: string }[]) => list.map((n) => n.id);

// trigger n1 → n2 → condition n3, with then n4 and else n5: the only shape before AREA-316.
const full = () => model(step("n2", "n1"), condition("n3", "n2"), step("n4", "n3", "then"), step("n5", "n3", "else"));
// Four parallel branches after the trigger, and three levels of conditions in the first.
const wide = () =>
  model(
    condition("c1", "n1"),
    condition("c2", "c1", "then"),
    condition("c3", "c2", "else"),
    step("deep", "c3", "then"),
    step("deep2", "c3", "then"),
    step("low", "c1", "else"),
    step("b2", "n1"),
    step("b3", "n1"),
    step("b3a", "b3"),
    condition("b3b", "b3"),
    step("b4", "n1"),
  );

describe("the document", () => {
  // Case 1: what the editor saved before AREA-316 opens, and is saved back the same.
  test("a workflow saved before parallel branches is saved back identical", () => {
    const old: Graph = {
      version: 1,
      name: "Ping",
      nodes: [
        { id: "n1", type: "trigger", service: "timeblock", action: "every", fields: { value: 1, unit: "days" } },
        { id: "n2", type: "reaction", service: "discord", reaction: "send_message", fields: { text: "Hi" }, continue_on_failure: true },
        { id: "n3", type: "condition", match: "any", tests: [{ value: "{{ n1.weekday }}", operator: "is", compare_to: "saturday" }] },
        { id: "n4", type: "reaction", service: "discord", reaction: "send_message", fields: { text: "a" } },
        { id: "n5", type: "reaction", service: "discord", reaction: "send_message", fields: { text: "b" } },
      ],
      connections: [
        { from: "n1", to: "n2" },
        { from: "n2", to: "n3" },
        { from: "n3", to: "n4", output: "then" },
        { from: "n3", to: "n5", output: "else" },
      ],
    };
    expect(JSON.parse(JSON.stringify(toGraph(fromGraph(old)!)))).toEqual(old);
  });

  test("a field nobody filled in is left out, so the server sees it as missing", () => {
    const g = toGraph({ name: "x", nodes: [{ ...trigger, fields: { value: "", unit: "days", list: [""] } }] });
    expect(g.nodes?.[0].fields).toEqual({ unit: "days" });
  });

  test("parallel branches and nested conditions read back as the same model", () => {
    expect(fromGraph(toGraph(wide()))).toEqual(wide());
    expect(fromGraph(toGraph(emptyModel("x")))).toEqual(emptyModel("x"));
  });

  test("a document the builder cannot draw whole gives null", () => {
    const g = toGraph(full());
    const reaction = (id: string) => ({ id, type: "reaction" as const, service: "discord", reaction: "send_message" });
    const node = (...more: NonNullable<Graph["nodes"]>) => ({ ...g, nodes: [...(g.nodes ?? []), ...more] });
    const link = (h: Graph, ...more: NonNullable<Graph["connections"]>) => ({ ...h, connections: [...(h.connections ?? []), ...more] });
    const cases: Record<string, Graph> = {
      "two triggers": node({ id: "x", type: "trigger", service: "timeblock", action: "every" }),
      orphan: node(reaction("z")),
      rejoined: link(g, { from: "n4", to: "n5" }),
      "a loop apart": link(node(reaction("x"), reaction("y")), { from: "x", to: "y" }, { from: "y", to: "x" }),
      "an unknown next node": link(g, { from: "n4", to: "ghost" }),
      "an unknown previous node": link(node(reaction("x")), { from: "ghost", to: "x" }),
      "an output from a reaction": link(node(reaction("x")), { from: "n4", to: "x", output: "then" }),
      "no output from a condition": link(node(reaction("x")), { from: "n3", to: "x" }),
      "the same id twice": node(reaction("n5")),
    };
    for (const [name, doc] of Object.entries(cases)) expect(fromGraph(doc), name).toBeNull();
  });
});

describe("the canvas", () => {
  test("the then branch goes above the line and the else branch below it", () => {
    const { nodes, slots } = layout(full());
    expect(nodes.find((n) => n.id === "n3")).toEqual({ id: "n3", kind: "condition", col: 2, row: 0 });
    expect(nodes.find((n) => n.id === "n4")).toEqual({ id: "n4", kind: "reaction", col: 3, row: -1 });
    expect(nodes.find((n) => n.id === "n5")).toEqual({ id: "n5", kind: "reaction", col: 3, row: 1 });
    expect(slots.filter((s) => !s.beside)).toEqual([
      { from: "n4", col: 4, row: -1 },
      { from: "n5", col: 4, row: 1 },
    ]);
  });

  test("an empty branch has its slot right after the condition, on its own side", () => {
    expect(layout(model(condition("n2", "n1"))).slots.filter((s) => !s.beside)).toEqual([
      { from: "n2", output: "then", col: 2, row: -1 },
      { from: "n2", output: "else", col: 2, row: 1 },
    ]);
  });

  test("every node, and every output of a condition, has one slot", () => {
    const { slots } = layout(wide());
    const places = slots.map((s) => `${s.from}.${s.output}`);
    const want = wide().nodes.flatMap((n) => (n.kind === "condition" ? [`${n.id}.then`, `${n.id}.else`] : [`${n.id}.undefined`]));
    expect(places.sort()).toEqual(want.sort());
  });

  // Case 4: three levels and four branches.
  test("nothing overlaps: one node or end slot per cell, and each branch keeps its rows to itself", () => {
    const m = wide();
    const { nodes, slots } = layout(m);
    const cells = [...nodes, ...slots.filter((s) => !s.beside)].map((c) => `${c.col},${c.row}`);
    expect(new Set(cells).size).toBe(cells.length);
    // Links stay within the rows of the branch they lead to: rows that do not interleave mean links that do not cross.
    const rows = (id: string) => {
      const inside = (n?: string) => n === id || (n !== undefined && pathTo(m, n).some((p) => p.id === id));
      const r = [...nodes.filter((n) => inside(n.id)), ...slots.filter((s) => inside(s.from))].map((c) => c.row);
      return [Math.min(...r), Math.max(...r)];
    };
    for (const n of m.nodes) {
      const siblings = m.nodes.filter((s) => s.from !== undefined && s.from === n.from && s.id !== n.id);
      for (const s of siblings) expect(rows(n.id)[1] < rows(s.id)[0] || rows(s.id)[1] < rows(n.id)[0], `${n.id} and ${s.id}`).toBe(true);
    }
  });

  test("without a trigger, the only slot is the trigger's", () => {
    expect(layout(emptyModel())).toEqual({ nodes: [], links: [], slots: [{ col: 0, row: 0 }] });
  });

  test("with no place pointed at, a node goes to the end of the first branch", () => {
    expect(endPlace(emptyModel()).from).toBeUndefined();
    expect(endPlace(full()).from).toBe("n4");
    expect(endPlace(model(condition("n2", "n1")))).toEqual({ from: "n2", output: "then" });
  });
});

describe("editing", () => {
  // Case 6: the keys of another branch are not offered.
  test("a node can use only the keys of the nodes before it on its path", () => {
    expect(ids(pathTo(full(), "n5"))).toEqual(["n1", "n2", "n3"]);
    expect(ids(pathTo(wide(), "deep"))).toEqual(["n1", "c1", "c2", "c3"]);
    expect(ids(pathTo(wide(), "b3a"))).toEqual(["n1", "b3"]);
    expect(pathTo(full(), "n1")).toEqual([]);
  });

  test("ids are new", () => {
    expect(nextId(full())).toBe("n6");
    expect(nextId(emptyModel())).toBe("n1");
  });

  // Cases 2 and 3.
  test("a node goes to any place, beside what is there; a condition goes in a condition", () => {
    const two = addNode(full(), { from: "n1" }, step("n6"));
    expect(ids(after(two, "n1"))).toEqual(["n2", "n6"]);
    const nested = addNode(full(), { from: "n3", output: "then" }, newCondition("n6"));
    expect(ids(after(nested, "n3", "then"))).toEqual(["n4", "n6"]);
    expect(addNode(emptyModel(), { from: "n1" }, step("n9")).nodes).toEqual([]);
    expect(addNode(full(), {}, { ...trigger, id: "n9" })).toEqual(full()); // one trigger only
  });

  test("the trigger is changed, not removed; a condition takes its branches with it", () => {
    expect(triggerOf(removeNode(full(), "n1"))).toEqual(trigger);
    expect(ids(removeNode(full(), "n3").nodes)).toEqual(["n1", "n2"]);
    expect(ids(removeNode(wide(), "c1").nodes)).toEqual(["n1", "b2", "b3", "b3a", "b3b", "b4"]);
  });

  test("what followed a removed reaction follows the node before it, on the same output", () => {
    expect(nodeOf(removeNode(full(), "n2"), "n3")?.from).toBe("n1");
    const m = removeNode(model(condition("c", "n1"), step("a", "c", "else"), step("b", "a"), step("d", "a")), "a");
    expect(ids(after(m, "c", "else"))).toEqual(["b", "d"]);
  });

  test("cutting the link into a node drops it and everything after it", () => {
    expect(ids(truncateAt(full(), "n2").nodes)).toEqual(["n1"]);
    expect(ids(truncateAt(full(), "n4").nodes)).toEqual(["n1", "n2", "n3", "n5"]);
    expect(ids(truncateAt(wide(), "c2").nodes)).toEqual(["n1", "c1", "low", "b2", "b3", "b3a", "b3b", "b4"]);
    expect(truncateAt(full(), "n1")).toEqual(full()); // the trigger has no incoming link
  });

  test("a reaction moves to another place, even after what followed it", () => {
    const m = moveNode(full(), "n2", { from: "n4" });
    expect(nodeOf(m, "n2")?.from).toBe("n4");
    expect(nodeOf(m, "n3")?.from).toBe("n1");
    expect(moveNode(full(), "n2", { from: "n2" })).toEqual(full());
    expect(moveNode(full(), "n1", { from: "n2" })).toEqual(full()); // the trigger stays
  });

  test("a condition moves with its branches, never into them", () => {
    const m = moveNode(wide(), "c2", { from: "c1", output: "else" });
    expect(ids(after(m, "c1", "else"))).toEqual(["low", "c2"]);
    expect(ids(pathTo(m, "deep"))).toEqual(["n1", "c1", "c2", "c3"]);
    expect(m.nodes).toHaveLength(wide().nodes.length);
    expect(moveNode(wide(), "c1", { from: "deep" })).toEqual(wide());
    expect(moveNode(wide(), "c1", { from: "c1", output: "else" })).toEqual(wide());
  });
});
