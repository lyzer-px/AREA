"use client";

import { useMutation } from "@tanstack/react-query";
import { call, useApi } from "../lib/api";
import Field from "./field";

// ResendLink asks for a new confirmation link. The answer is the same for any email (UC-A2 3a),
// so whatever happens, the same message is shown.
export default function ResendLink() {
  const api = useApi();
  const resend = useMutation({ mutationFn: (email: string) => call(api.POST("/account/confirm/resend", { body: { email } })) });
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        resend.mutate(String(new FormData(e.currentTarget).get("email")));
      }}
    >
      <Field name="email" label="Email" type="email" autoComplete="email" />
      <button type="submit" disabled={resend.isPending}>
        {resend.isPending ? "Sending…" : "Send a new link"}
      </button>
      {(resend.isSuccess || resend.isError) && <p role="status">If this address has an account waiting for confirmation, a new link is on its way.</p>}
    </form>
  );
}
