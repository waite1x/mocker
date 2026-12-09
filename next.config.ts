import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  output: "standalone",
  basePath: (() => {
    const segments = (process.env.NEXT_PUBLIC_BASE_PATH ?? "").split("/").filter(Boolean);
    return segments.length ? `/${segments.join("/")}` : undefined;
  })(),
  serverExternalPackages: ["sql.js"],
  outputFileTracingIncludes: { "/*": ["./node_modules/sql.js/dist/sql-wasm.wasm"] },
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
  async rewrites() {
    const segments = (process.env.MOCK_API_PREFIX ?? "/mock").split("/").filter(Boolean);
    const prefix = segments.length ? `/${segments.join("/")}` : "/mock";
    return { beforeFiles: [
      { source: prefix, destination: "/api/runtime" },
      { source: `${prefix}/:path*`, destination: "/api/runtime/:path*" },
    ] };
  },
};

export default nextConfig;
