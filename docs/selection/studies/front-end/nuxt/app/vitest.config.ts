import vue from "@vitejs/plugin-vue";
import { defineConfig } from "vitest/config";

// Plain Vue component tests, without starting Nuxt.
export default defineConfig({
  plugins: [vue()],
  test: { environment: "happy-dom" },
});
