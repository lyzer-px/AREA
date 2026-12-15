import type { Lang } from "./i18n";
import type { Translate } from "./messages";

// when says when something happened as the mockups do: "Today, 09:12", "Yesterday, 18:40", "Mon 8 Dec, 08:00".
export function when(
  t: Translate,
  lang: Lang,
  iso: string,
  now = new Date(),
): string {
  const d = new Date(iso);
  const time = d.toLocaleTimeString(lang, {
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
  });
  const days = Math.round((startOfDay(now) - startOfDay(d)) / 86_400_000);
  if (days === 0) return t("time.today", { time });
  if (days === 1) return t("time.yesterday", { time });
  const weekday = d.toLocaleDateString(lang, { weekday: "short" });
  const month = d.toLocaleDateString(lang, { month: "short" });
  return `${weekday} ${d.getDate()} ${month}, ${time}`;
}

const startOfDay = (d: Date) =>
  new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime();
