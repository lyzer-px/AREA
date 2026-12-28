import { expect, test } from "vitest";
import { translate } from "./i18n";
import { when } from "./when";

const t = (
  key: Parameters<typeof translate>[1],
  vars?: Parameters<typeof translate>[2],
) => translate("en", key, vars);
const now = new Date(2026, 11, 15, 12, 0);

test("today, yesterday, then the day and date", () => {
  expect(when(t, "en", new Date(2026, 11, 15, 9, 12).toISOString(), now)).toBe(
    "Today, 09:12",
  );
  expect(when(t, "en", new Date(2026, 11, 14, 18, 40).toISOString(), now)).toBe(
    "Yesterday, 18:40",
  );
  expect(when(t, "en", new Date(2026, 11, 8, 8, 0).toISOString(), now)).toBe(
    "Tue 8 Dec, 08:00",
  );
});
