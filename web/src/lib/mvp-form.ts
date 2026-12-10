import type { components } from "../api/schema";

// The fixed form of the MVP workflow (AREA-312): a time block, a Discord message, one condition on the time
// block's keys, then a second Discord message. The builder (SCR-09) replaces it later.

export type Graph = components["schemas"]["Graph"];

export const units = ["minutes", "hours", "days", "months", "years"] as const;
export const clockKeys = ["time", "date", "weekday"] as const;
export const operators = ["is", "is_not", "contains", "does_not_contain", "starts_with", "ends_with", "is_empty", "is_not_empty"] as const;

export type MvpForm = {
  name: string;
  value: string; // the time block's integer, as typed: empty until filled in
  unit: (typeof units)[number];
  timeZone: string;
  firstText: string;
  key: (typeof clockKeys)[number];
  operator: (typeof operators)[number];
  compareTo: string;
  secondText: string;
};

// is_empty and is_not_empty compare with nothing.
export function takesValue(operator: string): boolean {
  return operator !== "is_empty" && operator !== "is_not_empty";
}

export function emptyForm(timeZone: string): MvpForm {
  return { name: "", value: "", unit: "minutes", timeZone, firstText: "", key: "weekday", operator: "is", compareTo: "", secondText: "" };
}

// toDocument gives the UC-W1 document, as the server answers it back: an empty value or compare_to is left out.
export function toDocument(f: MvpForm): Graph {
  const test = { value: `{{ clock.${f.key} }}`, operator: f.operator, ...(takesValue(f.operator) && f.compareTo !== "" && { compare_to: f.compareTo }) };
  return {
    version: 1,
    name: f.name,
    nodes: [
      { id: "clock", type: "trigger", service: "timeblock", action: "every", fields: { ...(f.value !== "" && { value: Number(f.value) }), unit: f.unit, time_zone: f.timeZone } },
      { id: "first_message", type: "reaction", service: "discord", reaction: "send_message", fields: { text: f.firstText } },
      { id: "check", type: "condition", match: "all", tests: [test] },
      { id: "second_message", type: "reaction", service: "discord", reaction: "send_message", fields: { text: f.secondText } },
    ],
    connections: [
      { from: "clock", to: "first_message" },
      { from: "first_message", to: "check" },
      { from: "check", output: "then", to: "second_message" },
    ],
  };
}

// fromDocument gives the form back, or null when doc is not exactly a document toDocument makes: then this page
// cannot edit it without losing part of it.
export function fromDocument(doc: Graph): MvpForm | null {
  const node = (id: string) => doc.nodes?.find((n) => n.id === id);
  const clock = node("clock")?.fields ?? {};
  const test = node("check")?.tests?.[0];
  const key = /^\{\{ clock\.(\w+) \}\}$/.exec(test?.value ?? "")?.[1];
  const form = {
    name: doc.name,
    value: typeof clock.value === "number" ? String(clock.value) : "",
    unit: clock.unit,
    timeZone: clock.time_zone,
    firstText: node("first_message")?.fields?.text,
    key,
    operator: test?.operator,
    compareTo: test?.compare_to ?? "",
    secondText: node("second_message")?.fields?.text,
  } as MvpForm;
  const known = units.includes(form.unit) && clockKeys.includes(form.key) && operators.includes(form.operator);
  return known && same(toDocument(form), doc) ? form : null;
}

// same compares two JSON values, whatever the order of the keys of their objects.
function same(a: unknown, b: unknown): boolean {
  if (typeof a !== "object" || a === null || typeof b !== "object" || b === null) return a === b;
  if (Array.isArray(a) !== Array.isArray(b)) return false;
  const ka = Object.keys(a);
  const kb = Object.keys(b);
  return ka.length === kb.length && ka.every((k) => same((a as Record<string, unknown>)[k], (b as Record<string, unknown>)[k]));
}
