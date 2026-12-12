import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

// The build is embedded by app/server/screen. base "./" keeps every URL relative, so the page and its files load under the /<token>/ prefix the app serves at.
export default defineConfig({
  base: "./",
  plugins: [react(), tailwindcss()],
  resolve: { alias: { "@": new URL("./src", import.meta.url).pathname } },
  build: { outDir: "../server/screen/build/dist", emptyOutDir: true },
});
