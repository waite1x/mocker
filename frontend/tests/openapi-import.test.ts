import { describe, expect, it, vi } from "vitest";
import { bundleOpenApi } from "../src/lib/openapi-import";

describe("OpenAPI browser document preparation", () => {
  it("bundles YAML and nested JSON references relative to their own documents", async () => {
    const source = [
      "openapi: 3.0.3",
      "paths:",
      "  /demo:",
      "    get:",
      "      parameters:",
      "        - $ref: './parts/params.json#/page'",
      "        - $ref: './parts/params.json#/size'",
    ].join("\n");
    const load = vi.fn(async (url: string) => {
      if (url === "https://example.org/parts/params.json") {
        return JSON.stringify({
          page: { name: "page", schema: { $ref: "./types.yaml#/number" } },
          size: { name: "size", schema: { $ref: "./types.yaml#/number" } },
        });
      }
      if (url === "https://example.org/parts/types.yaml") return "number: {type: integer}";
      throw new Error(url);
    });
    const document = await bundleOpenApi(source, "https://example.org/spec.yaml", load);
    expect(load).toHaveBeenCalledTimes(2);
    expect(document).toMatchObject({
      paths: {
        "/demo": {
          get: {
            parameters: [
              { name: "page", schema: { type: "integer" } },
              { name: "size", schema: { type: "integer" } },
            ],
          },
        },
      },
    });
  });

  it("rejects missing references before submitting a partial definition", async () => {
    const source = JSON.stringify({ openapi: "3.0.0", paths: { "/test": { $ref: "#/missing" } } });
    await expect(bundleOpenApi(source, "", vi.fn())).rejects.toThrow("Unresolved");
  });
});
