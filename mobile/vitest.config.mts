import { fileURLToPath } from "node:url";
import { defineConfig } from "vitest/config";

/* Unit tests cover the plain modules; screens are checked in a simulator. */
export default defineConfig({
  resolve: { alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) } },
  test: { include: ["src/**/*.test.ts"] },
});
