import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { api } from "../api";
import Builder from "../components/Builder";
import WorkflowList, { type Workflow } from "../components/WorkflowList";

export default function Dashboard() {
  const { t } = useTranslation();
  const [workflows, setWorkflows] = useState<Workflow[]>([]);

  useEffect(() => {
    api.GET("/workflows").then(({ data }) => setWorkflows(data ?? []));
  }, []);

  return (
    <>
      <h1>{t("dashboard.title")}</h1>
      <WorkflowList workflows={workflows} />
      <h2>{t("dashboard.builder")}</h2>
      <Builder />
    </>
  );
}
