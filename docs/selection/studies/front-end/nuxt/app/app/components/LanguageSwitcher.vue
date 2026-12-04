<script setup lang="ts">
// setLocale stores the choice in the i18n_locale cookie and loads the messages.
const { locale, locales, setLocale, t } = useI18n();
</script>

<template>
  <div role="group" :aria-label="t('lang.label')">
    <button
      v-for="l in locales"
      :key="l.code"
      type="button"
      :lang="l.code"
      :aria-pressed="locale === l.code"
      @click="setLocale(l.code)"
    >
      {{ l.name }}
    </button>
  </div>
</template>
