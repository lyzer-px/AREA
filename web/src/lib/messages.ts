// The English text for each error code of the API (3.6 Errors). `detail` is never shown.

const fallback = "Something went wrong. Try again.";

const codes: Record<string, string> = {
  wrong_credentials: "Wrong username or password.",
  account_not_confirmed: "Your account is not confirmed yet. Open the link we sent you, or ask for a new one.",
  account_unavailable: "This account is not available.",
  google_cancelled: "Google sign-in was cancelled.",
  google_failed: "Google sign-in failed. Try again.",
  google_email_unverified: "Your Google email address is not verified. Verify it with Google, then try again.",
  google_unavailable: "Google sign-in is not available on this server.",
  username_taken: "This username is taken.",
  already_confirmed: "Your account is already confirmed.",
  link_expired: "This link has expired. Ask for a new one below.",
  link_invalid: "This link is not valid.",
  not_signed_in: "Your session has ended. Sign in again.",
  not_found: "Not found. It may have been deleted.",
  invalid_input: "This workflow cannot be read by the server. Reload the page and try again.",
  connect_cancelled: "Connecting was cancelled.",
  connect_failed: "Connecting failed. Try again.",
  service_already_connected: "This service is already connected.",
  service_disabled: "This service is disabled on this server.",
  service_not_configured: "This service is not available on this server.",
  service_revoked: "A service of this workflow lost its access. Connect it again in Services.",
  workflow_not_complete: "This workflow is not complete: fill it in first.",
  run_in_progress: "This workflow is already running. Wait for the run to end.",
};

const reasons: Record<string, string> = {
  too_short: "Too short.",
  too_long: "Too long.",
  bad_characters: "Use only letters, digits, _, . and -.",
  invalid: "Not valid.",
  contains_username: "Must not contain your username.",
  contains_email: "Must not contain your email.",
  too_common: "Too common. Choose another one.",
};

export function message(code?: string): string {
  return (code && codes[code]) || fallback;
}

export function fieldMessage(reason?: string): string {
  return (reason && reasons[reason]) || fallback;
}

// too_many_attempts: the minutes left come from Retry-After, in seconds.
export function waitMessage(retryAfter: string | null): string {
  const minutes = Math.max(1, Math.ceil(Number(retryAfter) / 60) || 1);
  return `Too many attempts. Try again in ${minutes} ${minutes === 1 ? "minute" : "minutes"}.`;
}

// The problems of a saved workflow (UC-W3): an entry of missing has no error, it is a field to fill in.
const issues: Record<string, string> = {
  too_small: "Too small.",
  too_large: "Too large.",
  too_long: "Too long.",
  not_an_integer: "Use a whole number.",
  wrong_type: "Not the right kind of value.",
  unknown_option: "Choose one of the options.",
  unknown_time_zone: "Unknown time zone.",
  unknown_key: "This key does not exist here.",
  bad_key_path: "A {{ }} is not written right.",
  list_operator: "A list can only use contains, does not contain, is empty or is not empty.",
  bad_operator: "Unknown comparison.",
};

export function issueMessage(error?: string): string {
  if (!error) return "Required.";
  return issues[error] ?? "Not valid.";
}
