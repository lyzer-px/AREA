import { expect, test } from "vitest";
import { translate, type Lang } from "./i18n";
import { fieldMessage, issueMessage, message, waitMessage, type Translate } from "./messages";

const en: Translate = (key, vars) => translate("en", key, vars);
const fr: Translate = (key, vars) => translate("fr" satisfies Lang, key, vars);

test("an unknown code or reason gets the general message, in each language", () => {
  expect(message(en, "something_new")).toBe("Something went wrong. Try again.");
  expect(message(en)).toBe("Something went wrong. Try again.");
  expect(fieldMessage(en, "something_new")).toBe("Something went wrong. Try again.");
  expect(message(fr, "something_new")).toBe("Une erreur est survenue. Réessayez.");
});

test("the wait is in whole minutes, rounded up, in each language", () => {
  expect(waitMessage(en, "600")).toBe("Too many attempts. Try again in 10 minutes.");
  expect(waitMessage(en, "61")).toBe("Too many attempts. Try again in 2 minutes.");
  expect(waitMessage(en, "30")).toBe("Too many attempts. Try again in 1 minute.");
  expect(waitMessage(en, null)).toBe("Too many attempts. Try again in 1 minute.");
  expect(waitMessage(fr, "600")).toBe("Trop de tentatives. Réessayez dans 10 minutes.");
});

test("a missing field is required; an unknown problem is not valid", () => {
  expect(issueMessage(en)).toBe("Required.");
  expect(issueMessage(en, "unknown_time_zone")).toBe("Unknown time zone.");
  expect(issueMessage(en, "something_new")).toBe("Not valid.");
  expect(issueMessage(fr)).toBe("Obligatoire.");
});

test("a field reason has its text in English and French", () => {
  expect(fieldMessage(en, "too_short")).toBe("Too short.");
  expect(fieldMessage(fr, "too_short")).toBe("Trop court.");
});
