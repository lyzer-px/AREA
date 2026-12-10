import { expect, test } from "vitest";
import { fieldMessage, message, waitMessage } from "./messages";

test("an unknown code or reason gets the general message", () => {
  expect(message("something_new")).toBe("Something went wrong. Try again.");
  expect(message()).toBe("Something went wrong. Try again.");
  expect(fieldMessage("something_new")).toBe("Something went wrong. Try again.");
});

test("the wait is in whole minutes, rounded up", () => {
  expect(waitMessage("600")).toBe("Too many attempts. Try again in 10 minutes.");
  expect(waitMessage("61")).toBe("Too many attempts. Try again in 2 minutes.");
  expect(waitMessage("30")).toBe("Too many attempts. Try again in 1 minute.");
  expect(waitMessage(null)).toBe("Too many attempts. Try again in 1 minute.");
});
