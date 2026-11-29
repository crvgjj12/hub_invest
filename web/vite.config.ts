import { fileURLToPath, URL } from "node:url";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: {
      "@": fileURLToPath(new URL("./src", import.meta.url)),
    },
  },
  server: {
    // Em dev, o front fala com a API Go local.
    proxy: {
      "/api": "http://127.0.0.1:3333",
    },
  },
  build: {
    // Vai direto para a pasta embutida pelo go:embed.
    outDir: "../internal/webui/dist",
    // Não limpa: preserva o .gitignore que mantém a pasta no Git.
    emptyOutDir: false,
    sourcemap: false,
  },
});
