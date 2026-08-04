import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import { resolve } from "node:path";

export default defineConfig({
  plugins: [react()],
  // Relative asset URLs let the built UI be served from any path prefix.
  base: "./",
  build: {
    outDir: resolve(__dirname, "../viewer/webui/web"),
    emptyOutDir: true,
  },
  server: {
    proxy: { "/api": "http://127.0.0.1:4318" },
  },
});
