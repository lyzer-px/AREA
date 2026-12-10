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
