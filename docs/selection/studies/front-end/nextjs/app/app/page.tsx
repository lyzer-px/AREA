import { getTranslations } from "next-intl/server";
import { serverApi } from "@/lib/api";

// Rendered on the server: the API status is in the first HTML (checkpoints F1, F6).
export const dynamic = "force-dynamic";

export default async function Home() {
  const t = await getTranslations("home");
  const { data } = await serverApi().GET("/ping").catch(() => ({ data: undefined }));
  return (
    <>
      <h1>{t("title")}</h1>
      <p>{data ? t("api", { status: data.status }) : t("apiDown")}</p>
    </>
  );
}
