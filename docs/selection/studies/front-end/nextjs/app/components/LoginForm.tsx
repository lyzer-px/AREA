"use client";

import { useTranslations } from "next-intl";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { browserApi } from "@/lib/api";

export default function LoginForm() {
  const t = useTranslations("login");
  const router = useRouter();
  const [error, setError] = useState(false);

  async function submit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = new FormData(e.currentTarget);
    const { response } = await browserApi.POST("/login", {
      body: { username: String(form.get("username")), password: String(form.get("password")) },
    });
    if (response.ok) router.push("/dashboard");
    else setError(true);
  }

  return (
    <form onSubmit={submit}>
      <p>
        <label htmlFor="username">{t("username")}</label>
        <input id="username" name="username" autoComplete="username" required />
      </p>
      <p>
        <label htmlFor="password">{t("password")}</label>
        <input id="password" name="password" type="password" autoComplete="current-password" required />
      </p>
      {error && <p role="alert">{t("error")}</p>}
      <button type="submit">{t("submit")}</button>
    </form>
  );
}
