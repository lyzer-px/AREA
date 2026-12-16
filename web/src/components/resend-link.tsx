"use client";

import { useMutation } from "@tanstack/react-query";
import { call, useApi } from "../lib/api";
import { useT } from "../lib/lang";
import { CheckIcon } from "./icons";
import Field from "./field";

// ResendLink asks for a new confirmation link. The answer is the same for any email (UC-A2 3a),
// so whatever happens, the same message is shown. The heading and hint are given where the card has them.
export default function ResendLink({ email = "", heading, hint, bare = false }: { email?: string; heading?: string; hint?: string; bare?: boolean }) {
  const api = useApi();
  const { t } = useT();
  const resend = useMutation({ mutationFn: (address: string) => call(api.POST("/account/confirm/resend", { body: { email: address } })) });
  return (
    <>
      <form
        className={bare ? undefined : "card"}
        onSubmit={(e) => {
          e.preventDefault();
          resend.mutate(String(new FormData(e.currentTarget).get("email")));
        }}
      >
        {heading && <h2>{heading}</h2>}
        {hint && <p className="muted">{hint}</p>}
        <Field name="email" label={t("checkEmail.email")} type="email" autoComplete="email" defaultValue={email} />
        <button type="submit" className="btn" disabled={resend.isPending}>
          {resend.isPending ? t("checkEmail.sending") : t("checkEmail.send")}
        </button>
      </form>
      {(resend.isSuccess || resend.isError) && (
        <p role="status" className="banner banner-success">
          <CheckIcon />
          {t("checkEmail.resent")}
        </p>
      )}
    </>
  );
}
