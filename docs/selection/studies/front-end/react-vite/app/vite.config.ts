import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

const api = process.env.AREA_API_URL ?? "http://localhost:8080";

export default defineConfig({
  plugins: [react()],
  // Development only: /api/* is forwarded to the API, as nginx does in the image.
  server: {
    port: Number(process.env.PORT ?? 3000),
    proxy: { "/api": { target: api, rewrite: (path) => path.replace(/^\/api/, "") } },
  },
  test: { environment: "jsdom" },
});
