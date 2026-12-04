import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import Builder from "@/components/Builder";
import WorkflowList from "@/components/WorkflowList";
import { serverApi } from "@/lib/api";

// proxy.ts already refused requests without a session. The list is fetched
// on the server with the user's cookie, and rendered into the first HTML.
export default async function Dashboard() {
  const t = await getTranslations("dashboard");
  const cookie = (await cookies()).toString();
  const { data, response } = await serverApi(cookie).GET("/workflows");
  if (response.status === 401 || !data) redirect("/login");
  return (
    <>
      <h1>{t("title")}</h1>
      <WorkflowList workflows={data} />
      <h2>{t("builder")}</h2>
      <Builder />
    </>
  );
}
