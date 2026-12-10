"use client";

import { useMutation } from "@tanstack/react-query";
import Link from "next/link";
import Field from "../../components/field";
import { call, useApi } from "../../lib/api";

// SCR-05. Forgot password (UC-A6 1 to 4). The answer is the same for any email (3a),
// so whatever happens, the same message is shown.
export default function ForgotPassword() {
  const api = useApi();
  const request = useMutation({ mutationFn: (email: string) => call(api.POST("/password-reset", { body: { email } })) });
  return (
    <main>
      <h1>Forgot your password?</h1>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          request.mutate(String(new FormData(e.currentTarget).get("email")));
        }}
      >
        <Field name="email" label="Email" type="email" autoComplete="email" hint="We also send you your username." />
        <button type="submit" disabled={request.isPending}>
          {request.isPending ? "Sending…" : "Send a reset link"}
        </button>
        {(request.isSuccess || request.isError) && <p role="status">If an account uses this address, we sent a link. It works for 1 hour.</p>}
      </form>
      <p>
        <Link href="/sign-in">Back to sign in</Link>
      </p>
    </main>
  );
}
