import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { fileURLToPath } from "node:url";
import { defineConfig, loadEnv } from "vite";

const normalize = (value: string) => {
  const parts = value.split("/").filter(Boolean);
  return parts.length ? `/${parts.join("/")}` : "";
};
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), "");
  const basePath = normalize(env.VITE_BASE_PATH ?? env.NEXT_PUBLIC_BASE_PATH ?? "");
  const mockPrefix = normalize(env.VITE_MOCK_API_PREFIX ?? env.MOCK_API_PREFIX ?? "/mock") || "/mock";
  return {
    base: basePath ? `${basePath}/` : "/",
    define: {
      "import.meta.env.VITE_BASE_PATH": JSON.stringify(basePath),
      "import.meta.env.VITE_MOCK_API_PREFIX": JSON.stringify(mockPrefix),
    },
    plugins: [react(), tailwindcss()],
    resolve: { alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) } },
    build: { outDir: "web/dist", emptyOutDir: true },
    server: {
      host: "0.0.0.0",
      port: 5173,
      proxy: {
        [`${basePath}/api`]: "http://127.0.0.1:8080",
        [`${basePath}${mockPrefix}`]: "http://127.0.0.1:8080",
      },
    },
  };
});
