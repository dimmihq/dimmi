/*
 * The messenger widget's Vite config, apart from the dashboard's because
 * the widget is not React: its JSX compiles to the widget's own runtime,
 * which turns components into HTML strings. The build script and the
 * widget's tests both start from this file.
 */
import { createHash } from "node:crypto";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

import { defineConfig } from "vitest/config";

const runtime = fileURLToPath(new URL("./resources/widget/jsx/jsx-runtime.ts", import.meta.url));

/*
 * recordings are the lines a waiting caller hears, and lines the directory
 * they are served from beside the build's files, named after their content.
 */
export const recordings = fileURLToPath(new URL("./resources/widget/lines", import.meta.url));

function contentOf(directory: string): string {
  const hash = createHash("sha256");
  for (const name of fs.readdirSync(directory, { recursive: true, encoding: "utf8" }).sort()) {
    const file = path.join(directory, name);
    if (fs.statSync(file).isFile()) {
      hash.update(name).update(fs.readFileSync(file));
    }
  }

  return hash.digest("hex").slice(0, 8);
}

export const lines = `lines-${contentOf(recordings)}`;

export default defineConfig({
  publicDir: false,
  define: { __LINES__: JSON.stringify(lines) },
  resolve: {
    alias: { "widget-jsx/jsx-runtime": runtime, "widget-jsx/jsx-dev-runtime": runtime },
  },
  oxc: {
    jsx: { runtime: "automatic", importSource: "widget-jsx" },
  },
  test: {
    name: "widget",
    environment: "jsdom",
    globals: true,
    include: ["resources/widget/**/*.test.{ts,tsx}"],
  },
});
