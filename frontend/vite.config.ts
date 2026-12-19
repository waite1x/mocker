import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { fileURLToPath } from "node:url";
import { defineConfig, loadEnv } from "vite";

const normalize = (value: string) => {
  const parts = value.split("/").filter(Boolean);
  return parts.length ? `/${parts.join("/")}` : "";
};
const proxyPath = (value: string) => `^${value.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")}(?=$|[/?])`;
export default defineConfig(({ mode }) => {
  const envDir = fileURLToPath(new URL("..", import.meta.url));
  const env = loadEnv(mode, envDir, "");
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
    envDir,
    build: { outDir: "dist", emptyOutDir: true },
    server: {
      fs: { allow: [fileURLToPath(new URL(".", import.meta.url)), fileURLToPath(new URL("../backend/help", import.meta.url))] },
      host: "0.0.0.0",
      port: 5173,
      proxy: {
        [proxyPath(`${basePath}/api`)]: { target: "http://127.0.0.1:3000", changeOrigin: false },
        [proxyPath(`${basePath}${mockPrefix}`)]: { target: "http://127.0.0.1:3000", changeOrigin: false },
      },
    },
  };
});
