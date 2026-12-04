import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { api } from "../api";

export default function Home() {
  const { t } = useTranslation();
  const [status, setStatus] = useState<string | null>(null);

  useEffect(() => {
    api
      .GET("/ping")
      .then(({ data }) => setStatus(data?.status ?? null))
      .catch(() => setStatus(null));
  }, []);

  return (
    <>
      <h1>{t("home.title")}</h1>
      <p>{status ? t("home.api", { status }) : t("home.apiDown")}</p>
    </>
  );
}
