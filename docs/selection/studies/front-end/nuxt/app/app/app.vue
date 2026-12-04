<script setup lang="ts">
const { locale, t } = useI18n();
useHead({ htmlAttrs: { lang: locale } });
</script>

<template>
  <div>
    <header>
      <nav aria-label="Main">
        <NuxtLink to="/">{{ t("nav.home") }}</NuxtLink> ·
        <NuxtLink to="/login">{{ t("nav.login") }}</NuxtLink> ·
        <NuxtLink to="/dashboard">{{ t("nav.dashboard") }}</NuxtLink>
      </nav>
      <LanguageSwitcher />
    </header>
    <main>
      <NuxtPage />
    </main>
  </div>
</template>
