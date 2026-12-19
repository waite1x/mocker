import { describe, expect, it } from "vitest";
import { extractPathParameterNames, resolvePathParameters } from "../src/lib/http-path-params";

describe("HTTP path parameters", () => {
  it("extracts unique OpenAPI path variables without treating host, query or environment variables as path parameters", () => {
    expect(
      extractPathParameterNames(
        "https://{region}.example.com/{version}/users/{id}/posts/{id}?next={cursor}#{fragment}",
      ),
    ).toEqual(["version", "id"]);
    expect(extractPathParameterNames("{{baseUrl}}/users/{userId}?query={value}")).toEqual(["userId"]);
    expect(extractPathParameterNames("{{scheme}}://{{host}}/users/{id}")).toEqual(["id"]);
  });

  it("resolves only path placeholders and encodes the supplied values", () => {
    expect(
      resolvePathParameters(
        "https://{region}.example.com/users/{id}/posts/{postId}?next={cursor}",
        [
          { key: "region", value: "eu" },
          { key: "id", value: "a/b" },
          { key: "postId", value: "hello world" },
          { key: "cursor", value: "next" },
        ],
        (value) => value,
      ),
    ).toBe("https://{region}.example.com/users/a%2Fb/posts/hello%20world?next={cursor}");
  });

  it("expands environment variables and leaves disabled or empty values untouched", () => {
    expect(
      resolvePathParameters(
        "https://example.com/users/{id}/posts/{postId}/{empty}",
        [
          { key: "id", value: "{{userId}}", enabled: true },
          { key: "postId", value: "42", enabled: false },
          { key: "empty", value: "" },
        ],
        (value) => value.replace("{{userId}}", "user 1"),
      ),
    ).toBe("https://example.com/users/user%201/posts/{postId}/{empty}");
  });
});
