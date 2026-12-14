"use client";

import { useMutation } from "@tanstack/react-query";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useEffect, useState } from "react";
import Field from "../../components/field";
import { ApiError, call, useApi, useServerURL } from "../../lib/api";
import { message, waitMessage } from "../../lib/messages";

// SCR-01. Sign in, with a password or with Google (UC-A3, UC-A4).
export default function SignIn() {
  const api = useApi();
  const serverURL = useServerURL();
  const router = useRouter();
  const params = useSearchParams();
  const [googleError] = useState(() => params.get("error"));
  const [passwordChanged] = useState(() => params.has("password_changed"));

  // A refusal from Google (?error=<code>) or a new password (?password_changed, UC-A6 8): shown once, then dropped from the address bar.
  useEffect(() => {
    if (googleError || passwordChanged) window.history.replaceState(null, "", "/sign-in");
  }, [googleError, passwordChanged]);

  const signIn = useMutation({
    mutationFn: (body: { username: string; password: string }) => call(api.POST("/sessions", { body: { ...body, client: "web" } })),
    onSuccess: () => router.push("/workflows"),
    meta: { handles401: true },
  });

  const error = signIn.error;
  const code = error instanceof ApiError ? error.problem.code : googleError;
  const text = !error && !googleError ? null : code === "too_many_attempts" && error instanceof ApiError ? waitMessage(error.response.headers.get("Retry-After")) : message(code ?? undefined);

  return (
    <main>
      <h1>Sign in</h1>
      {passwordChanged && <p role="status">Your password was changed. Sign in with the new one.</p>}
      <form
        aria-describedby={text ? "sign-in-error" : undefined}
        onSubmit={(e) => {
          e.preventDefault();
          const form = new FormData(e.currentTarget);
          signIn.mutate({ username: String(form.get("username")), password: String(form.get("password")) });
        }}
      >
        <Field name="username" label="Username" autoComplete="username" />
        <Field name="password" label="Password" type="password" autoComplete="current-password" />
        {text && (
          <p id="sign-in-error" role="alert">
            {text}
            {code === "account_not_confirmed" && (
              <>
                {" "}
                <Link href="/check-email">Send a new link</Link>
              </>
            )}
          </p>
        )}
        <button type="submit" disabled={signIn.isPending}>
          {signIn.isPending ? "Signing in…" : "Sign in"}
        </button>
      </form>
      <p>
        <Link href="/forgot-password">Forgot your password?</Link>
      </p>
      <p>
        <a href={`${serverURL}/auth/google`}>Sign in with Google</a>
      </p>
      <p>
        No account yet? <Link href="/register">Register</Link>
      </p>
    </main>
  );
}
