// The texts of the API's answers, in the language in use. `detail` is never shown (3.6 Errors).
import { hasKey, type Key, type Vars } from "./i18n";

export type Translate = (key: Key, vars?: Vars) => string;

// message gives the text of an error code of the API, or the generic one for a code it does not know.
export function message(t: Translate, code?: string): string {
  const key = `err.${code}`;
  return code && hasKey(key) ? t(key) : t("err.fallback");
}

// fieldMessage gives the reason a field was refused (UC-A1 rules). A field can have its own wording for a reason.
export function fieldMessage(t: Translate, reason?: string, field?: string): string {
  const own = field && reason ? `reason.${field}.${reason}` : undefined;
  if (own && hasKey(own)) return t(own);
  const key = `reason.${reason}`;
  return reason && hasKey(key) ? t(key) : t("err.fallback");
}

// waitMessage tells how long to wait: Retry-After is in seconds, and at least one minute is shown.
export function waitMessage(t: Translate, retryAfter: string | null): string {
  const minutes = Math.max(1, Math.ceil(Number(retryAfter) / 60) || 1);
  return minutes === 1 ? t("wait.minute") : t("wait.minutes", { minutes });
}

// The problems of a saved workflow (UC-W3): a missing entry has no error, it is a field to fill in.
export function issueMessage(t: Translate, error?: string): string {
  if (!error) return t("issue.required");
  const key = `issue.${error}`;
  return hasKey(key) ? t(key) : t("issue.invalid");
}

// The label of a field of the catalogue: `time_zone` reads "Time zone".
export function fieldLabel(name: string): string {
  const s = name.replace(/_/g, " ");
  return s.charAt(0).toUpperCase() + s.slice(1);
}

// A problem of the last save at one field of a node (UC-W3), in words. short is the line under the node on the
// canvas; otherwise it is the line of the problems list. A missing entry is a field left empty.
export function fieldProblem(t: Translate, i: { field?: string; error?: string; key?: string }, short = false): string {
  const field = fieldLabel(i.field ?? "");
  if (!i.error) return t("builder.fieldEmpty", { field });
  if (i.error === "unknown_key") return short ? t("builder.unknownKeyIn", { field }) : t("builder.keyNotPublished", { field, key: i.key ?? "" });
  return i.field ? `${field}: ${issueMessage(t, i.error)}` : issueMessage(t, i.error);
}
