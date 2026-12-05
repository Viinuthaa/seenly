import { defineConfig } from "vitest/config";

export default defineConfig({
  define: {
    __API_URL__: JSON.stringify("https://api.seenly.test"),
    __GOOGLE_CLIENT_ID__: JSON.stringify("test-client.apps.googleusercontent.com"),
  },
  test: {
    environment: "jsdom",
    include: ["test/**/*.test.ts"],
  },
});
