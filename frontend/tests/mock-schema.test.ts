import { describe, expect, it } from "vitest";
import { endpointSchema, variantSchema } from "../src/lib/mock-schema";

describe("two-level API schema", () => {
  it("normalizes equivalent paths before enforcing method/path uniqueness", () => {
    const first = endpointSchema.parse({ name: "Users", method: "GET", path: "/users//:id/" });
    const duplicate = endpointSchema.parse({ name: "Users duplicate", method: "GET", path: "/users/:id" });
    const otherMethod = endpointSchema.parse({ name: "Create user", method: "POST", path: "/users/:id" });
    expect(first.path).toBe("/users/:id");
    expect(duplicate.path).toBe(first.path);
    expect(otherMethod.method).not.toBe(first.method);
    expect(endpointSchema.safeParse({ name: "Invalid", method: "GET", path: "/users?id=1" }).success).toBe(false);
  });

  it("validates independent conditional responses and response formats", () => {
    const condition = { name: "English", enabled: true, query: [{ key: "locale", operator: "equals", value: "en" }], headers: [], bodyFormat: "json", body: [], status: 201, responseType: "json", responseBody: '{"locale":"en"}', responseHeaders: { "x-locale": "en" } };
    const parsed = variantSchema.parse(condition);
    const second = variantSchema.parse({ ...condition, name: "Fallback", query: [], responseBody: '{"locale":"default"}' });
    expect(parsed.query).toHaveLength(1);
    expect(second.query).toHaveLength(0);
    expect(variantSchema.safeParse({ ...condition, responseBody: "not-json" }).success).toBe(false);
  });
});
