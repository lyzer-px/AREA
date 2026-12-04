<script setup lang="ts">
import { VueFlow, useVueFlow, type Edge, type Node } from "@vue-flow/core";

const { t } = useI18n();
const nodes = ref<Node[]>([
  { id: "trigger", position: { x: 0, y: 0 }, data: { label: t("dashboard.trigger") } },
  { id: "condition", position: { x: 0, y: 120 }, data: { label: t("dashboard.condition") } },
  { id: "reaction", position: { x: 0, y: 240 }, data: { label: t("dashboard.reaction") } },
]);
const edges = ref<Edge[]>([
  { id: "trigger-condition", source: "trigger", target: "condition" },
  { id: "condition-reaction", source: "condition", target: "reaction" },
]);

// Checkpoint F3: a link drawn with the mouse between two handles is added.
const { onConnect, addEdges } = useVueFlow();
onConnect((connection) => addEdges([connection]));
</script>

<template>
  <div style="height: 400px">
    <VueFlow v-model:nodes="nodes" v-model:edges="edges" fit-view />
  </div>
</template>
