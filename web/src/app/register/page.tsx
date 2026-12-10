"use client";

import { useMutation } from "@tanstack/react-query";
import Link from "next/link";
import { useRouter } from "next/navigation";
import Field from "../../components/field";
import { ApiError, call, fieldErrors, useApi } from "../../lib/api";
import { fieldMessage, message } from "../../lib/messages";

type Body = { username: string; email: string; password: string };

// SCR-02. Register (UC-A1). An email already used answers 202 like a success (4b).
export default function Register() {
  const api = useApi();
  const router = useRouter();
  const register = useMutation({
    mutationFn: (body: Body) => call(api.POST("/account", { body })),
    onSuccess: () => router.push("/check-email"),
  });

  const error = register.error;
  const code = error instanceof ApiError ? error.problem.code : undefined;
  const reasons = fieldErrors(error);
  const fieldError = (name: string) => (code === "username_taken" && name === "username" ? message(code) : reasons[name] !== undefined ? fieldMessage(reasons[name]) : undefined);
  const formError = error && code !== "username_taken" && Object.keys(reasons).length === 0 ? message(code) : undefined;

  return (
    <main>
      <h1>Register</h1>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          const form = new FormData(e.currentTarget);
          register.mutate({ username: String(form.get("username")), email: String(form.get("email")), password: String(form.get("password")) });
        }}
      >
        <Field name="username" label="Username" autoComplete="username" hint="3 to 30 characters: letters, digits, _, . and -." error={fieldError("username")} />
        <Field name="email" label="Email" type="email" autoComplete="email" error={fieldError("email")} />
        <Field
          name="password"
          label="Password"
          type="password"
          autoComplete="new-password"
          hint="12 to 128 characters. Not your username or email, and not a common password."
          error={fieldError("password")}
        />
        {formError && <p role="alert">{formError}</p>}
        <button type="submit" disabled={register.isPending}>
          {register.isPending ? "Registering…" : "Register"}
        </button>
      </form>
      <p>
        Already registered? <Link href="/sign-in">Sign in</Link>
      </p>
    </main>
  );
}
