import { resolve } from "node:path";
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

const root = resolve(__dirname, ".");

// https://vite.dev/config/
export default defineConfig({
  build: {
    outDir: "build"
  },
  server: {
    port: 3000,
    proxy: {
      "/api": {
        target: "http://127.0.0.1:8090",
        changeOrigin: true
      }
    }
  },
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: {
      "@assets": resolve(root, "src/assets"),
      "@ui": resolve(root, "src/ui"),
      "@components": resolve(root, "src/components"),
      "@icons": resolve(root, "src/icons"),
      "@utils": resolve(root, "src/utils"),
      "@static": resolve(root, "src/static"),
      "@pages": resolve(root, "src/pages"),
      "@hooks": resolve(root, "src/hooks"),
      "@typings": resolve(root, "src/typings"),
      "@api": resolve(root, "src/api")
    }
  }
});
