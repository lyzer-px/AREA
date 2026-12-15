"use client";

import { useMutation } from "@tanstack/react-query";
import { call, useApi } from "../lib/api";
import { useT } from "../lib/lang";
import Field from "./field";

// ResendLink asks for a new confirmation link. The answer is the same for any email (UC-A2 3a),
// so whatever happens, the same message is shown.
export default function ResendLink() {
  const api = useApi();
  const { t } = useT();
  const resend = useMutation({ mutationFn: (email: string) => call(api.POST("/account/confirm/resend", { body: { email } })) });
  return (
    <form
      className="card"
      onSubmit={(e) => {
        e.preventDefault();
        resend.mutate(String(new FormData(e.currentTarget).get("email")));
      }}
    >
      <Field name="email" label={t("checkEmail.email")} type="email" autoComplete="email" />
      <button type="submit" className="btn" disabled={resend.isPending}>
        {resend.isPending ? t("checkEmail.sending") : t("checkEmail.send")}
      </button>
      {(resend.isSuccess || resend.isError) && (
        <p role="status" className="banner banner-success">
          {t("checkEmail.resent")}
        </p>
      )}
    </form>
  );
}
