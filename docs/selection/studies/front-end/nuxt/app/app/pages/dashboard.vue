<script setup lang="ts">
// middleware/auth.ts refuses requests without a session before this page renders.
definePageMeta({ middleware: "auth" });

const { t } = useI18n();
const api = useApi();
const { data } = await useAsyncData("workflows", async () => (await api.GET("/workflows")).data ?? []);
</script>

<template>
  <h1>{{ t("dashboard.title") }}</h1>
  <WorkflowList :workflows="data ?? []" />
  <h2>{{ t("dashboard.builder") }}</h2>
  <!-- The node editor needs the browser: it is not rendered on the server. -->
  <ClientOnly>
    <WorkflowBuilder />
  </ClientOnly>
</template>
