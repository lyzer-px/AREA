"use client";

import { useMutation } from "@tanstack/react-query";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import Field from "../../components/field";
import { ApiError, call, fieldErrors, useApi } from "../../lib/api";
import { fieldMessage, message } from "../../lib/messages";

// SCR-06. New password (UC-A6 5 to 8), opened from the email's link /reset-password?token=….
// The token is kept in memory and dropped from the address bar (3.7 Tokens).
export default function ResetPassword() {
  const api = useApi();
  const router = useRouter();
  const [token, setToken] = useState<string | null>();

  useEffect(() => {
    const t = new URLSearchParams(window.location.search).get("token");
    if (t) window.history.replaceState(null, "", "/reset-password");
    queueMicrotask(() => setToken((old) => old ?? t)); // StrictMode runs this twice: keep the first token
  }, []);

  const reset = useMutation({
    mutationFn: (new_password: string) => call(api.POST("/password-reset/confirm", { body: { token: token ?? "", new_password } })),
    onSuccess: () => router.push("/sign-in?password_changed=1"),
  });

  if (token === undefined) return <main />;
  const code = token === null ? "link_invalid" : reset.error instanceof ApiError ? reset.error.problem.code : undefined;
  if (code === "link_expired" || code === "link_invalid") {
    return (
      <main>
        <h1>Choose a new password</h1>
        <p role="alert">{message(code)}</p>
        <p>
          <Link href="/forgot-password">Ask for a new link</Link>
        </p>
      </main>
    );
  }

  const reason = fieldErrors(reset.error).new_password;
  return (
    <main>
      <h1>Choose a new password</h1>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          reset.mutate(String(new FormData(e.currentTarget).get("new_password")));
        }}
      >
        <Field
          name="new_password"
          label="New password"
          type="password"
          autoComplete="new-password"
          hint="12 to 128 characters. Not your username or email, and not a common password. Every device signed in to your account will be signed out."
          error={reason !== undefined ? fieldMessage(reason) : undefined}
        />
        {reset.isError && reason === undefined && <p role="alert">{message(code)}</p>}
        <button type="submit" disabled={reset.isPending}>
          {reset.isPending ? "Saving…" : "Change password"}
        </button>
      </form>
    </main>
  );
}
