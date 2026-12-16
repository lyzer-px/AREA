import type { components } from "../api/schema";

// The workflow as the builder edits it (SCR-09), and its conversion to and from the document the API stores.
// Structure rules (UC-W3): one trigger; reactions in a line; at most one condition, at the end of that line; its
// then and else branches hold reactions and never rejoin. A document of another shape is not editable here.

export type Graph = components["schemas"]["Graph"];
type GNode = components["schemas"]["Node"];
type Connection = components["schemas"]["Connection"];
export type Test = components["schemas"]["Test"];
export type Fields = Record<string, unknown>;

// A trigger or a reaction: the catalogue's operation `op` of `service`, with the values of its fields.
export type Step = { id: string; service: string; op: string; fields: Fields; continueOnFailure: boolean };
export type Condition = { id: string; match: "all" | "any"; tests: Test[]; then: Step[]; else: Step[] };
export type Model = { name: string; trigger: Step | null; chain: Step[]; condition: Condition | null };
// Where a new node goes: the trigger, the end of the line, or the end of the then or else branch.
export type Line = "trigger" | "main" | "then" | "else";

export const operators = ["is", "is_not", "contains", "does_not_contain", "starts_with", "ends_with", "is_empty", "is_not_empty"] as const;
export const takesValue = (operator: string) => operator !== "is_empty" && operator !== "is_not_empty";

export function emptyModel(name = ""): Model {
  return { name, trigger: null, chain: [], condition: null };
}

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
  const nodes: GNode[] = [];
  const connections: Connection[] = [];
  const link = (from: string, to: string, output?: "then" | "else") => connections.push({ from, to, ...(output && { output }) });
  const reaction = (s: Step): GNode => ({
    id: s.id,
    type: "reaction",
    service: s.service,
    reaction: s.op,
    fields: clean(s.fields),
    ...(s.continueOnFailure && { continue_on_failure: true }),
  });
  if (!m.trigger) return { version: 1, name: m.name, nodes, connections };

  nodes.push({ id: m.trigger.id, type: "trigger", service: m.trigger.service, action: m.trigger.op, fields: clean(m.trigger.fields) });
  let prev = m.trigger.id;
  for (const s of m.chain) {
    nodes.push(reaction(s));
    link(prev, s.id);
    prev = s.id;
  }
  const c = m.condition;
  if (c) {
    nodes.push({ id: c.id, type: "condition", match: c.match, tests: c.tests.map(test) });
    link(prev, c.id);
    for (const [output, steps] of [
      ["then", c.then],
      ["else", c.else],
    ] as const) {
      let from = c.id;
      steps.forEach((s, i) => {
        nodes.push(reaction(s));
        link(from, s.id, i === 0 ? output : undefined);
        from = s.id;
      });
    }
  }
  return { version: 1, name: m.name, nodes, connections };
}

// fromGraph reads a document back into the model, or gives null when the builder cannot draw it whole.
export function fromGraph(g: Graph): Model | null {
  const nodes = g.nodes ?? [];
  const conns = g.connections ?? [];
  const byId = new Map(nodes.map((n) => [n.id, n]));
  if (byId.size !== nodes.length) return null;
  if (nodes.length === 0) return conns.length === 0 ? emptyModel(g.name) : null;
  const triggers = nodes.filter((n) => n.type === "trigger");
  if (triggers.length !== 1) return null;

  const trigger = triggers[0];
  const used = new Set<string>([trigger.id]);
  const outOf = (id: string) => conns.filter((c) => c.from === id);
  const step = (n: GNode): Step => ({
    id: n.id,
    service: n.service ?? "",
    op: (n.type === "trigger" ? n.action : n.reaction) ?? "",
    fields: { ...n.fields },
    continueOnFailure: n.continue_on_failure === true,
  });

  // The reactions from `first` on, one after another, until the end of the line or a condition.
  const line = (first: string | undefined): { steps: Step[]; cond?: GNode } | null => {
    const steps: Step[] = [];
    let id = first;
    while (id !== undefined) {
      const n = byId.get(id);
      if (!n || used.has(id) || n.type === "trigger") return null;
      used.add(id);
      if (n.type === "condition") return { steps, cond: n };
      const outs = outOf(id);
      if (outs.length > 1 || outs.some((c) => c.output)) return null;
      steps.push(step(n));
      id = outs[0]?.to;
    }
    return { steps };
  };

  const starts = outOf(trigger.id);
  if (starts.length > 1 || starts.some((c) => c.output)) return null;
  const main = line(starts[0]?.to);
  if (!main) return null;

  let condition: Condition | null = null;
  if (main.cond) {
    const c = main.cond;
    if (c.match !== "all" && c.match !== "any") return null;
    const outs = outOf(c.id);
    if (outs.some((x) => x.output !== "then" && x.output !== "else")) return null;
    const branch = (output: "then" | "else") => {
      const found = outs.filter((x) => x.output === output);
      if (found.length > 1) return null;
      const r = line(found[0]?.to);
      return r && !r.cond ? r.steps : null;
    };
    const then = branch("then");
    const otherwise = branch("else");
    if (!then || !otherwise) return null;
    condition = { id: c.id, match: c.match, tests: (c.tests ?? []).map((t) => ({ ...t })), then, else: otherwise };
  }
  if (used.size !== nodes.length) return null;
  return { name: g.name, trigger: step(trigger), chain: main.steps, condition };
}

// nextId gives an id no node of the workflow has yet.
export function nextId(m: Model): string {
  const used = new Set<string>([...(m.trigger ? [m.trigger.id] : []), ...m.chain.map((s) => s.id), ...(m.condition ? [m.condition.id, ...m.condition.then.map((s) => s.id), ...m.condition.else.map((s) => s.id)] : [])]);
  let n = 1;
  while (used.has(`n${n}`)) n++;
  return `n${n}`;
}

export function addStep(m: Model, line: Line, step: Step): Model {
  if (line === "trigger") return { ...m, trigger: step };
  if (!m.trigger) return m;
  if (line === "main") return { ...m, chain: [...m.chain, step] };
  const c = m.condition;
  if (!c) return m;
  return { ...m, condition: line === "then" ? { ...c, then: [...c.then, step] } : { ...c, else: [...c.else, step] } };
}

export function addCondition(m: Model, id: string): Model {
  if (!m.trigger || m.condition) return m;
  return { ...m, condition: { id, match: "all", tests: [{ value: "", operator: "is" }], then: [], else: [] } };
}

// mapStep changes the node `id`, wherever it is; the trigger too.
export function mapStep(m: Model, id: string, f: (s: Step) => Step): Model {
  const fix = (s: Step) => (s.id === id ? f(s) : s);
  return {
    ...m,
    trigger: m.trigger && fix(m.trigger),
    chain: m.chain.map(fix),
    condition: m.condition && { ...m.condition, then: m.condition.then.map(fix), else: m.condition.else.map(fix) },
  };
}

export function mapCondition(m: Model, id: string, f: (c: Condition) => Condition): Model {
  return m.condition?.id === id ? { ...m, condition: f(m.condition) } : m;
}

// removeNode takes out a reaction, or the condition with both its branches. The trigger stays: it is changed, not removed.
export function removeNode(m: Model, id: string): Model {
  if (m.trigger?.id === id) return m;
  if (m.condition?.id === id) return { ...m, condition: null };
  return {
    ...m,
    chain: m.chain.filter((s) => s.id !== id),
    condition: m.condition && { ...m.condition, then: m.condition.then.filter((s) => s.id !== id), else: m.condition.else.filter((s) => s.id !== id) },
  };
}

// truncateAt removes the node `id` and everything after it on its segment: the rest of its line, and the condition
// too when `id` is on the main chain (the condition follows the chain). It is "cut the link into this node".
export function truncateAt(m: Model, id: string): Model {
  if (m.trigger?.id === id) return m; // the trigger has no incoming link
  if (m.condition?.id === id) return { ...m, condition: null };
  const i = m.chain.findIndex((s) => s.id === id);
  if (i >= 0) return { ...m, chain: m.chain.slice(0, i), condition: null };
  const c = m.condition;
  if (!c) return m;
  for (const output of ["then", "else"] as const) {
    const j = c[output].findIndex((s) => s.id === id);
    if (j >= 0) return { ...m, condition: { ...c, [output]: c[output].slice(0, j) } };
  }
  return m;
}

// stepOf gives the trigger or reaction with this id, wherever it is.
export function stepOf(m: Model, id: string): Step | undefined {
  return [m.trigger, ...m.chain, ...(m.condition?.then ?? []), ...(m.condition?.else ?? [])].find((s) => s?.id === id) ?? undefined;
}

// earlier gives the nodes that run before `id` on its path, trigger first: only their keys can be used in it.
export function earlier(m: Model, id: string): Step[] {
  if (!m.trigger || m.trigger.id === id) return [];
  const path = [m.trigger];
  const i = m.chain.findIndex((s) => s.id === id);
  if (i >= 0) return [...path, ...m.chain.slice(0, i)];
  if (!m.condition) return [];
  if (m.condition.id === id) return [...path, ...m.chain];
  for (const output of ["then", "else"] as const) {
    const j = m.condition[output].findIndex((s) => s.id === id);
    if (j >= 0) return [...path, ...m.chain, ...m.condition[output].slice(0, j)];
  }
  return [];
}

// layout places the nodes on a grid: the trigger and the line in row 0, then branch above (-1), else below (+1).
// Slots are the empty places where a node can be added, each dashed from the node before it.
export type Placed = { id: string; kind: "trigger" | "reaction" | "condition"; col: number; row: number };
export type Link = { from: string; to: string; label?: "then" | "else" };
export type Slot = { line: Line; from?: string; col: number; row: number };

export function layout(m: Model): { nodes: Placed[]; links: Link[]; slots: Slot[] } {
  const nodes: Placed[] = [];
  const links: Link[] = [];
  if (!m.trigger) return { nodes, links, slots: [{ line: "trigger", col: 0, row: 0 }] };

  nodes.push({ id: m.trigger.id, kind: "trigger", col: 0, row: 0 });
  let prev = m.trigger.id;
  let col = 0;
  for (const s of m.chain) {
    col++;
    nodes.push({ id: s.id, kind: "reaction", col, row: 0 });
    links.push({ from: prev, to: s.id });
    prev = s.id;
  }
  if (!m.condition) return { nodes, links, slots: [{ line: "main", from: prev, col: col + 1, row: 0 }] };

  const c = m.condition;
  col++;
  nodes.push({ id: c.id, kind: "condition", col, row: 0 });
  links.push({ from: prev, to: c.id });
  const slots: Slot[] = [];
  for (const [line, steps, row] of [
    ["then", c.then, -1],
    ["else", c.else, 1],
  ] as const) {
    let from = c.id;
    let at = col;
    steps.forEach((s, i) => {
      at++;
      nodes.push({ id: s.id, kind: "reaction", col: at, row });
      links.push({ from, to: s.id, ...(i === 0 && { label: line }) });
      from = s.id;
    });
    slots.push({ line, from, col: at + 1, row });
  }
  return { nodes, links, slots };
}
