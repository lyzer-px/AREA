"use client";

import { useMutation } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { ApiError, call, useApi } from "../lib/api";
import { useT } from "../lib/lang";

// SignOut ends this session only (UC-A5), then goes to /sign-in.
export default function SignOut() {
  const api = useApi();
  const router = useRouter();
  const { t } = useT();
  const signOut = useMutation({
    mutationFn: () => call(api.DELETE("/sessions/current")),
    onSuccess: () => router.replace("/sign-in"),
  });
  // A 401 means the session had already ended: app/providers.tsx goes to /sign-in.
  const failed = signOut.isError && !(signOut.error instanceof ApiError && signOut.error.response.status === 401);
  return (
    <>
      <button type="button" className="btn" onClick={() => signOut.mutate()} disabled={signOut.isPending}>
        {t("nav.signOut")}
      </button>
      {failed && (
        <span role="alert" className="field-error">
          {t("common.signOutFailed")}
        </span>
      )}
    </>
  );
}
