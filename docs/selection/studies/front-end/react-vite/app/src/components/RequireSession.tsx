// Session gate (checkpoint F2), in the browser. The server has already sent
// the page and its script; the session is checked only once the script runs.
import { useEffect, useState } from "react";
import { Navigate } from "react-router";
import { api } from "../api";

export default function RequireSession({ children }: { children: React.ReactNode }) {
  const [state, setState] = useState<"checking" | "ok" | "refused">("checking");

  useEffect(() => {
    api
      .GET("/me")
      .then(({ response }) => setState(response.ok ? "ok" : "refused"))
      .catch(() => setState("refused"));
  }, []);

  if (state === "refused") return <Navigate to="/login" replace />;
  if (state === "checking") return <p aria-busy="true">…</p>;
  return children;
}
