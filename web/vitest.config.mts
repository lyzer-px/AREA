import { defineConfig } from "vitest/config";

// Component tests run in a simulated browser (docs/development/testing.md, Web client).
export default defineConfig({
  test: { environment: "jsdom" },
});
