<script setup lang="ts">
// Names come from the API. {{ }} escapes them, so markup is shown as text (F7).
defineProps<{ workflows: { id: number; name: string }[] }>();
</script>

<template>
  <ul>
    <li v-for="w in workflows" :key="w.id">{{ w.name }}</li>
  </ul>
</template>
