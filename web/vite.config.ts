import { fileURLToPath, URL } from "node:url";

import react from "@vitejs/plugin-react";
import { defineConfig, loadEnv } from "vite";

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), "");

  const apiTarget =
    env.VITE_DEV_API_TARGET?.trim() ||
    "http://localhost:8080";

  return {
    plugins: [
      react(),
    ],

    resolve: {
      alias: {
        "@": fileURLToPath(
          new URL("./src", import.meta.url),
        ),
      },
    },

    server: {
      host: "0.0.0.0",
      port: 5173,
      strictPort: true,

      proxy: {
        "/api": {
          target: apiTarget,
          changeOrigin: true,
          secure: false,
        },

        "/healthz": {
          target: apiTarget,
          changeOrigin: true,
          secure: false,
        },

        "/readyz": {
          target: apiTarget,
          changeOrigin: true,
          secure: false,
        },
      },
    },

    preview: {
      host: "0.0.0.0",
      port: 4173,
      strictPort: true,
    },

    build: {
      outDir: "dist",
      emptyOutDir: true,

      sourcemap:
        mode !== "production",

      target: "es2022",
    },
  };
});
