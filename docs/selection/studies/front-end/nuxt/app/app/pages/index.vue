<script setup lang="ts">
// Rendered on the server: the API status is in the first HTML (checkpoints F1, F6).
const { t } = useI18n();
const api = useApi();
const { data } = await useAsyncData("ping", async () => (await api.GET("/ping")).data ?? null);
</script>

<template>
  <h1>{{ t("home.title") }}</h1>
  <p>{{ data ? t("home.api", { status: data.status }) : t("home.apiDown") }}</p>
</template>
