<script setup lang="ts">
const { t } = useI18n();
const api = useApi();
const username = ref("");
const password = ref("");
const error = ref(false);

async function submit() {
  const { response } = await api.POST("/login", {
    body: { username: username.value, password: password.value },
  });
  if (response.ok) await navigateTo("/dashboard");
  else error.value = true;
}
</script>

<template>
  <h1>{{ t("login.title") }}</h1>
  <form @submit.prevent="submit">
    <p>
      <label for="username">{{ t("login.username") }}</label>
      <input id="username" v-model="username" name="username" autocomplete="username" required >
    </p>
    <p>
      <label for="password">{{ t("login.password") }}</label>
      <input
        id="password"
        v-model="password"
        name="password"
        type="password"
        autocomplete="current-password"
        required
      >
    </p>
    <p v-if="error" role="alert">{{ t("login.error") }}</p>
    <button type="submit">{{ t("login.submit") }}</button>
  </form>
</template>
