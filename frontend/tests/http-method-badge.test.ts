import { describe, expect, it } from "vitest";
import { httpMethodBadge } from "../src/lib/http-method-badge";

describe("HTTP method badges", () => {
  it("uses Swagger UI colors and short labels", () => {
    expect(httpMethodBadge("get")).toEqual({ label: "GET", fullLabel: "GET", color: "#61affe" });
    expect(httpMethodBadge("post")).toEqual({ label: "POST", fullLabel: "POST", color: "#49cc90" });
    expect(httpMethodBadge("delete")).toEqual({ label: "DEL", fullLabel: "DELETE", color: "#f93e3e" });
    expect(httpMethodBadge("patch")).toEqual({ label: "PTCH", fullLabel: "PATCH", color: "#50e3c2" });
    expect(httpMethodBadge("options")).toEqual({ label: "OPT", fullLabel: "OPTIONS", color: "#0d5aa7" });
  });

  it("keeps every badge at four characters or fewer", () => {
    for (const method of ["GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "TRACE", "CONNECT", "PROPFIND"]) {
      expect(httpMethodBadge(method).label.length).toBeLessThanOrEqual(4);
    }
    expect(httpMethodBadge("PROPFIND")).toEqual({
      label: "PROP",
      fullLabel: "PROPFIND",
      color: "#000000",
    });
  });
});
