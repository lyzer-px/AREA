import type { components } from "../api/schema";

// The workflow as the builder edits it (SCR-09), and its conversion to and from the document the API stores.
// Structure rules (UC-W3): one trigger, and a tree after it. A node may lead to several nodes, which run side by side;
// a condition leads to its then and else branches; branches never rejoin. So each node but the trigger comes after
// exactly one other, and that is how the model holds the tree. A document of another shape is not editable here.

export type Graph = components["schemas"]["Graph"];
type GNode = components["schemas"]["Node"];
export type Test = components["schemas"]["Test"];
export type Fields = Record<string, unknown>;

export type Output = "then" | "else";
// Where a node is: after the node `from`, on its `output` when that is a condition. The trigger comes after nothing.
export type Place = { from?: string; output?: Output };
// A trigger or a reaction: the catalogue's operation `op` of `service`, with the values of its fields.
export type Step = Place & { id: string; kind: "trigger" | "reaction"; service: string; op: string; fields: Fields; continueOnFailure: boolean };
export type Condition = Place & { id: string; kind: "condition"; match: "all" | "any"; tests: Test[] };
export type ModelNode = Step | Condition;
export type Model = { name: string; nodes: ModelNode[] };

export const operators = ["is", "is_not", "contains", "does_not_contain", "starts_with", "ends_with", "is_empty", "is_not_empty"] as const;
export const takesValue = (operator: string) => operator !== "is_empty" && operator !== "is_not_empty";

export function emptyModel(name = ""): Model {
  return { name, nodes: [] };
}

export const nodeOf = (m: Model, id: string | undefined) => m.nodes.find((n) => n.id === id);
export const triggerOf = (m: Model) => m.nodes.find((n) => n.kind === "trigger");
// after gives the nodes that come right after `from`: one per parallel branch, in the order they were added.
export const after = (m: Model, from: string, output?: Output) => m.nodes.filter((n) => n.from === from && n.output === output);

// clean leaves out the fields nobody filled in, so a required one reads as missing to the server; a list drops its blank lines.
function clean(f: Fields): Fields {
  return Object.fromEntries(
    Object.entries(f).flatMap(([k, v]): [string, unknown][] => {
      const kept = Array.isArray(v) ? v.filter((x) => x !== "") : v;
      return kept === "" || kept === undefined || (Array.isArray(kept) && kept.length === 0) ? [] : [[k, kept]];
    }),
  );
}

function test(t: Test): Test {
  return { value: t.value, operator: t.operator, ...(takesValue(t.operator) && t.compare_to ? { compare_to: t.compare_to } : {}) };
}

export function toGraph(m: Model): Graph {
  return {
    version: 1,
    name: m.name,
    nodes: m.nodes.map((n): GNode => {
      if (n.kind === "condition") return { id: n.id, type: "condition", match: n.match, tests: n.tests.map(test) };
      const step = { id: n.id, type: n.kind, service: n.service, [n.kind === "trigger" ? "action" : "reaction"]: n.op, fields: clean(n.fields) };
      return { ...step, ...(n.continueOnFailure && { continue_on_failure: true }) };
    }),
    connections: m.nodes.flatMap((n) => (n.from ? [{ from: n.from, to: n.id, ...(n.output && { output: n.output }) }] : [])),
  };
}

// fromGraph reads a document back into the model, or gives null when the builder cannot draw it whole.
export function fromGraph(g: Graph): Model | null {
  const docs = g.nodes ?? [];
  const conns = g.connections ?? [];
  const nodes: ModelNode[] = [];
  for (const n of docs) {
    const into = conns.filter((c) => c.to === n.id);
    if (into.length !== (n.type === "trigger" ? 0 : 1)) return null;
    const place: Place = into[0] ? { from: into[0].from, ...(into[0].output && { output: into[0].output as Output }) } : {};
    if (n.type === "condition") {
      if (n.match !== "all" && n.match !== "any") return null;
      nodes.push({ ...place, id: n.id, kind: "condition", match: n.match, tests: (n.tests ?? []).map((t) => ({ ...t })) });
    } else {
      const op = (n.type === "trigger" ? n.action : n.reaction) ?? "";
      nodes.push({ ...place, id: n.id, kind: n.type, service: n.service ?? "", op, fields: { ...n.fields }, continueOnFailure: n.continue_on_failure === true });
    }
  }
  const m = { name: g.name, nodes };
  const ids = new Set(nodes.map((n) => n.id));
  if (ids.size !== nodes.length || conns.some((c) => !ids.has(c.to))) return null;
  if (nodes.length > 0 && nodes.filter((n) => n.kind === "trigger").length !== 1) return null;
  for (const n of nodes) {
    if (n.kind === "trigger") continue;
    const from = nodeOf(m, n.from);
    if (!from || (from.kind === "condition") !== (n.output === "then" || n.output === "else") || (from.kind !== "condition" && n.output)) return null;
    if (pathTo(m, n.id)[0]?.kind !== "trigger") return null; // a loop, cut off from the trigger
  }
  return m;
}

// nextId gives an id no node of the workflow has yet.
export function nextId(m: Model): string {
  let n = 1;
  while (nodeOf(m, `n${n}`)) n++;
  return `n${n}`;
}

// addNode puts a node at a place; beside the nodes already there, it starts a parallel branch.
export function addNode(m: Model, { from, output }: Place, node: ModelNode): Model {
  if (from ? !nodeOf(m, from) : triggerOf(m)) return m;
  return { ...m, nodes: [...m.nodes, { ...node, from, output }] };
}

export function newCondition(id: string): Condition {
  return { id, kind: "condition", match: "all", tests: [{ value: "", operator: "is" }] };
}

export function mapStep(m: Model, id: string, f: (s: Step) => Step): Model {
  return { ...m, nodes: m.nodes.map((n) => (n.id === id && n.kind !== "condition" ? f(n) : n)) };
}

export function mapCondition(m: Model, id: string, f: (c: Condition) => Condition): Model {
  return { ...m, nodes: m.nodes.map((n) => (n.id === id && n.kind === "condition" ? f(n) : n)) };
}

// removeNode takes out a reaction, and what followed it follows the node before it; or a condition with all its
// branches. The trigger stays: it is changed, not removed.
export function removeNode(m: Model, id: string): Model {
  const gone = nodeOf(m, id);
  if (!gone || gone.kind === "trigger") return m;
  if (gone.kind === "condition") return truncateAt(m, id);
  return { ...m, nodes: m.nodes.filter((n) => n !== gone).map((n) => (n.from === id ? { ...n, from: gone.from, output: gone.output } : n)) };
}

// truncateAt removes the node `id` and everything after it. It is "cut the link into this node".
export function truncateAt(m: Model, id: string): Model {
  if (triggerOf(m)?.id === id) return m; // the trigger has no incoming link
  return { ...m, nodes: m.nodes.filter((n) => n.id !== id && !pathTo(m, n.id).some((p) => p.id === id)) };
}

// canFollow says whether the node `id` can be moved after `from`: not after itself, nor, for a condition, which moves
// with its branches, after a node of those.
export function canFollow(m: Model, id: string, from: string): boolean {
  return from !== id && !(nodeOf(m, id)?.kind === "condition" && pathTo(m, from).some((n) => n.id === id));
}

// moveNode takes a reaction to another place, and what followed it follows the node before it; or a condition with all
// its branches. The trigger stays.
export function moveNode(m: Model, id: string, place: Place): Model {
  const n = nodeOf(m, id);
  if (!n || n.kind === "trigger" || !place.from || !nodeOf(m, place.from) || !canFollow(m, id, place.from)) return m;
  if (n.kind === "reaction") return addNode(removeNode(m, id), place, n);
  return { ...m, nodes: [...m.nodes.filter((x) => x !== n), { ...n, from: place.from, output: place.output }] };
}

// pathTo gives the nodes that run before `id` on its path, trigger first: only their keys can be used in it.
export function pathTo(m: Model, id: string): ModelNode[] {
  const path: ModelNode[] = [];
  for (let n = nodeOf(m, nodeOf(m, id)?.from); n && !path.includes(n); n = nodeOf(m, n.from)) path.unshift(n);
  return path;
}

// layout places the nodes on a grid, each a column after the one before it. The first branch of a node goes on its
// row and the others below; a condition's then branches go above it and its else branches below. Each branch has its
// rows to itself, so nothing overlaps. Slots are the places where a node can be added: at the end of each branch, and,
// marked `beside`, next to what already follows a node, to start a parallel branch.
export type Placed = { id: string; kind: ModelNode["kind"]; col: number; row: number };
export type Link = { from: string; to: string; label?: Output };
export type Slot = Place & { col: number; row: number; beside?: true };

export function layout(m: Model): { nodes: Placed[]; links: Link[]; slots: Slot[] } {
  const nodes: Placed[] = [];
  const links: Link[] = [];
  const slots: Slot[] = [];
  const trigger = triggerOf(m);
  if (!trigger) return { nodes, links, slots: [{ col: 0, row: 0 }] };

  // The rows a node's branches take above and below its own.
  const spans = new Map<string, { up: number; down: number }>();
  const height = (list: ModelNode[]) => list.reduce((sum, n) => sum + span(n).up + 1 + span(n).down, 0);
  const span = (n: ModelNode): { up: number; down: number } => {
    const known = spans.get(n.id);
    if (known) return known;
    const next = after(m, n.id);
    const s =
      n.kind === "condition"
        ? { up: height(after(m, n.id, "then")) || 1, down: height(after(m, n.id, "else")) || 1 } // an empty branch: its slot
        : next.length > 0
          ? { up: span(next[0]).up, down: height(next) - 1 - span(next[0]).up }
          : { up: 0, down: 0 };
    spans.set(n.id, s);
    return s;
  };

  const place = (n: ModelNode, col: number, row: number) => {
    nodes.push({ id: n.id, kind: n.kind, col, row });
    if (n.from) links.push({ from: n.from, to: n.id, ...(n.output && { label: n.output }) });
    const { up } = span(n);
    const branches = n.kind === "condition" ? ([["then", row - up, row - 1], ["else", row + 1, row + 1]] as const) : ([[undefined, row - up, row]] as const);
    for (const [output, top, empty] of branches) {
      const next = after(m, n.id, output);
      const at = { from: n.id, ...(output && { output }), col: col + 1 };
      slots.push(next.length > 0 ? { ...at, row, beside: true } : { ...at, row: empty });
      let first = top;
      for (const child of next) {
        place(child, col + 1, first + span(child).up);
        first += span(child).up + 1 + span(child).down;
      }
    }
  };
  place(trigger, 0, 0);
  return { nodes, links, slots };
}

// endPlace is where a node goes when no place was pointed at: the end of the first branch, or the trigger.
export function endPlace(m: Model): Place {
  const { from, output } = layout(m).slots.find((s) => !s.beside)!;
  return { from, output };
}
