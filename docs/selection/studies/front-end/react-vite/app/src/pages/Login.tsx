import { useState } from "react";
import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router";
import { api } from "../api";

export default function Login() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const [error, setError] = useState(false);

  async function submit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = new FormData(e.currentTarget);
    const { response } = await api.POST("/login", {
      body: { username: String(form.get("username")), password: String(form.get("password")) },
    });
    if (response.ok) void navigate("/dashboard");
    else setError(true);
  }

  return (
    <>
      <h1>{t("login.title")}</h1>
      <form onSubmit={submit}>
        <p>
          <label htmlFor="username">{t("login.username")}</label>
          <input id="username" name="username" autoComplete="username" required />
        </p>
        <p>
          <label htmlFor="password">{t("login.password")}</label>
          <input id="password" name="password" type="password" autoComplete="current-password" required />
        </p>
        {error && <p role="alert">{t("login.error")}</p>}
        <button type="submit">{t("login.submit")}</button>
      </form>
    </>
  );
}
