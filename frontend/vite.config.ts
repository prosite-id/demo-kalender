import { defineConfig } from "vite";

// In development the API (backend, port 8080 by default) is reached through the same origin.
export default defineConfig({
  server: {
    proxy: {
      "/v1": "http://localhost:8080",
      "/healthz": "http://localhost:8080",
    },
  },
});
