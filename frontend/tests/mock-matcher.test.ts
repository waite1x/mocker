import { describe, expect, it } from "vitest";
import { matchPath, matchesConditions } from "../src/lib/mock-matcher";
import type { MockVariant } from "../src/lib/mock-types";

const variant: Pick<MockVariant, "query" | "headers" | "body" | "bodyFormat"> = {
  query: [{ key: "locale", operator: "equals", value: "zh" }],
  headers: [{ key: "x-client", operator: "contains", value: "web" }],
  bodyFormat: "json", body: [{ key: "$.orders[*].sku", operator: "equals", value: "A-1" }],
};

function request(overrides: Partial<{ method: string; path: string; search: string; headers: HeadersInit; body: string }> = {}) {
  const url = new URL(`http://localhost${overrides.path ?? "/api/users/42"}${overrides.search ?? "?locale=zh"}`);
  return { method: overrides.method ?? "POST", pathname: url.pathname, url, headers: new Headers(overrides.headers ?? { "x-client": "web-v2" }), bodyText: overrides.body ?? '{"orders":[{"sku":"A-1"}]}' };
}

describe("mock rule matcher", () => {
  it("matches method, path params, query, headers and nested JSONPath array values", () => {
    expect(matchesConditions(variant, request())).toBe(true);
  });

  it("supports single and multi-segment path wildcards", () => {
    expect(matchPath("/assets/*", "/assets/logo.svg")).toBe(true);
    expect(matchPath("/api/**", "/api/v1/users/42")).toBe(true);
    expect(matchPath("/assets/*", "/assets/icons/logo.svg")).toBe(false);
  });

  it("requires every configured condition to match", () => {
    expect(matchesConditions(variant, request({ search: "?locale=en" }))).toBe(false);
    expect(matchesConditions(variant, request({ headers: { "x-client": "mobile" } }))).toBe(false);
    expect(matchesConditions(variant, request({ body: "not-json" }))).toBe(false);
  });

  it("matches XML node text and attributes", () => {
    const xmlVariant: typeof variant = { ...variant, query: [], headers: [], bodyFormat: "xml", body: [
      { key: "order.item[0].@_sku", operator: "equals", value: "A-1" },
      { key: "order.item[0].#text", operator: "contains", value: "Widget" },
    ] };
    expect(matchesConditions(xmlVariant, request({ method: "PUT", search: "", body: "<order><item sku=\"A-1\">Widget XL</item></order>" }))).toBe(true);
  });

  it("rejects malformed XML and safely handles invalid regular expressions", () => {
    const xmlVariant: typeof variant = { ...variant, bodyFormat: "xml", body: [{ key: "order.id", operator: "exists" }] };
    expect(matchesConditions(xmlVariant, request({ body: "<order>" }))).toBe(false);
    expect(matchesConditions({ ...variant, body: [{ key: "$.id", operator: "regex", value: "[" }] }, request({ body: '{"id":"x"}' }))).toBe(false);
  });
});
