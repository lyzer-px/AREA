import { expect, test } from "vitest";
import { fromDocument, toDocument, type Graph, type MvpForm } from "./mvp-form";

const form: MvpForm = {
  name: "Saturday ping",
  value: "1",
  unit: "days",
  timeZone: "Europe/Paris",
  firstText: "It is {{ clock.time }}",
  key: "weekday",
  operator: "is",
  compareTo: "saturday",
  secondText: "Weekend! {{ first_message.message_id }}",
};

// Test case 1.
test("toDocument gives the MVP document, and fromDocument the form back", () => {
  const doc = toDocument(form);
  expect(doc).toEqual({
    version: 1,
    name: "Saturday ping",
    nodes: [
      { id: "clock", type: "trigger", service: "timeblock", action: "every", fields: { value: 1, unit: "days", time_zone: "Europe/Paris" } },
      { id: "first_message", type: "reaction", service: "discord", reaction: "send_message", fields: { text: "It is {{ clock.time }}" } },
      { id: "check", type: "condition", match: "all", tests: [{ value: "{{ clock.weekday }}", operator: "is", compare_to: "saturday" }] },
      { id: "second_message", type: "reaction", service: "discord", reaction: "send_message", fields: { text: "Weekend! {{ first_message.message_id }}" } },
    ],
    connections: [
      { from: "clock", to: "first_message" },
      { from: "first_message", to: "check" },
      { from: "check", output: "then", to: "second_message" },
    ],
  });
  expect(fromDocument(doc)).toEqual(form);
  // As the server answers it: JSON, keys in another order.
  expect(fromDocument(JSON.parse(JSON.stringify({ ...doc, version: 1 })))).toEqual(form);
});

test("an empty value and an empty comparison are left out, and come back empty", () => {
  const draft = { ...form, value: "", operator: "is_empty" as const, compareTo: "" };
  const doc = toDocument(draft);
  expect(doc.nodes?.[0].fields).toEqual({ unit: "days", time_zone: "Europe/Paris" });
  expect(doc.nodes?.[2].tests).toEqual([{ value: "{{ clock.weekday }}", operator: "is_empty" }]);
  expect(fromDocument(doc)).toEqual(draft);
});

// Test case 2.
test.each<[string, (doc: Graph) => void]>([
  ["a fifth node", (d) => d.nodes?.push({ id: "extra", type: "reaction", service: "discord", reaction: "send_message", fields: { text: "x" } })],
  ["an else branch", (d) => d.connections?.push({ from: "check", output: "else", to: "first_message" })],
  ["two tests", (d) => d.nodes?.[2].tests?.push({ value: "{{ clock.date }}", operator: "is", compare_to: "2026-12-12" })],
  ["another service", (d) => Object.assign(d.nodes![1], { service: "github" })],
  ["another node id", (d) => Object.assign(d.nodes![0], { id: "timer" })],
  ["match any", (d) => Object.assign(d.nodes![2], { match: "any" })],
  ["another key", (d) => Object.assign(d.nodes![2].tests![0], { value: "{{ first_message.message_id }}" })],
  ["continue on failure", (d) => Object.assign(d.nodes![1], { continue_on_failure: true })],
  ["an unknown unit", (d) => Object.assign(d.nodes![0].fields!, { unit: "weeks" })],
])("fromDocument refuses %s", (_, change) => {
  const doc = toDocument(form);
  change(doc);
  expect(fromDocument(doc)).toBeNull();
});
