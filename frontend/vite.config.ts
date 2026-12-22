import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { fileURLToPath } from "node:url";
import { defineConfig, loadEnv } from "vite";

const normalize = (value: string) => {
  const parts = value.split("/").filter(Boolean);
  return parts.length ? `/${parts.join("/")}` : "";
};
const proxyPath = (value: string) => `^${value.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")}(?=$|[/?])`;
export default defineConfig(({ command, mode }) => {
  const envDir = fileURLToPath(new URL("..", import.meta.url));
  const env = loadEnv(mode, envDir, "");
  const webSubPath = normalize(env.WEB_SUB_PATH ?? "");
  const mockPrefix = normalize(env.VITE_MOCK_API_PREFIX ?? env.MOCK_API_PREFIX ?? "/mock") || "/mock";
  return {
    base: command === "serve" ? (webSubPath ? `${webSubPath}/` : "/") : "./",
    plugins: [
      react(),
      tailwindcss(),
      {
        name: "web-sub-path-base",
        transformIndexHtml(html) {
          const href = command === "serve" && webSubPath ? `${webSubPath}/` : "/";
          return html.replace(
            /(<base\b[^>]*\bhref=")[^"]*("[^>]*\bdata-web-sub-path\b[^>]*>)/,
            (_match, prefix: string, suffix: string) => `${prefix}${href}${suffix}`,
          ).replace(
            /<meta\b[^>]*\bdata-mock-api-prefix\b[^>]*>/,
            (tag) => tag.replace(/\bcontent="[^"]*"/, `content="${mockPrefix}"`),
          );
        },
      },
    ],
    resolve: { alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) } },
    envDir,
    build: { outDir: "dist", emptyOutDir: true },
    server: {
      fs: { allow: [fileURLToPath(new URL(".", import.meta.url)), fileURLToPath(new URL("../backend/help", import.meta.url))] },
      host: "0.0.0.0",
      port: 5173,
      proxy: {
        [proxyPath(`${webSubPath}/api`)]: { target: "http://127.0.0.1:3000", changeOrigin: false },
        [proxyPath(`${webSubPath}${mockPrefix}`)]: { target: "http://127.0.0.1:3000", changeOrigin: false },
      },
    },
  };
});
