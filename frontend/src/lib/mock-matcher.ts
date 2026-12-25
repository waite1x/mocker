import { XMLParser, XMLValidator } from "fast-xml-parser";
import type { MockVariant } from "@/lib/mock-types";

export type MatchRequest = { method: string; pathname: string; url: URL; headers: Headers; bodyText: string };

export function matchesConditions(variant: Pick<MockVariant, "query" | "headers" | "body" | "bodyFormat">, request: MatchRequest) {
  if (!variant.query.every((condition) => checkCondition(request.url.searchParams.getAll(condition.key), condition))) return false;
  if (!variant.headers.every((condition) => checkCondition(request.headers.get(condition.key) === null ? [] : [request.headers.get(condition.key)!], condition))) return false;
  if (variant.body.length) {
    let parsed: unknown;
    try {
      if (variant.bodyFormat === "json") parsed = JSON.parse(request.bodyText);
      else {
        if (XMLValidator.validate(request.bodyText) !== true) return false;
        parsed = new XMLParser({ ignoreAttributes: false, attributeNamePrefix: "@_", textNodeName: "#text", parseTagValue: true, trimValues: true }).parse(request.bodyText);
      }
    } catch { return false; }
    if (!variant.body.every((condition) => checkCondition(getValues(parsed, condition.key), condition))) return false;
  }
  return true;
}

export function matchPath(pattern: string, path: string) {
  const source = pattern.split("/").filter(Boolean); const target = path.split("/").filter(Boolean);
  const visit = (i: number, j: number): boolean => {
    if (i === source.length) return j === target.length;
    if (source[i] === "**") return visit(i + 1, j) || (j < target.length && visit(i, j + 1));
    if (j === target.length) return false;
    if (source[i] === "*" || source[i].startsWith(":")) return visit(i + 1, j + 1);
    return decodeURIComponent(source[i]) === decodeURIComponent(target[j]) && visit(i + 1, j + 1);
  };
  try { return visit(0, 0); } catch { return false; }
}

function getValues(root: unknown, rawPath: string): unknown[] {
  const path = rawPath.trim().replace(/^\$\.?/, "");
  if (!path || path === "$") return [root];
  const tokens = path.replace(/\[['"]?([^\]'" ]+)['"]?\]/g, ".$1").split(".").filter(Boolean);
  const step = (value: unknown, index: number): unknown[] => {
    if (index >= tokens.length) return [value];
    const token = tokens[index];
    if (token === "*") return (Array.isArray(value) ? value : value && typeof value === "object" ? Object.values(value) : []).flatMap((child) => step(child, index + 1));
    if (/^\d+$/.test(token)) return Array.isArray(value) ? step(value[Number(token)], index + 1) : step(value, index + 1);
    if (value && typeof value === "object" && Object.prototype.hasOwnProperty.call(value, token)) return step((value as Record<string, unknown>)[token], index + 1);
    return [];
  };
  return step(root, 0);
}

function checkCondition(values: unknown[], condition: { operator: string; value?: string }) {
  if (condition.operator === "exists") return values.some((value) => value !== undefined && value !== null);
  if (condition.operator === "not_exists") return values.every((value) => value === undefined || value === null);
  if (!values.length) return false;
  if (condition.operator === "not_equals" || condition.operator === "not_contains") {
    const present = values.filter((value) => value !== undefined && value !== null);
    if (!present.length) return false;
    return present.every((value) => {
      const actual = typeof value === "string" ? value : JSON.stringify(value);
      return condition.operator === "not_equals" ? actual !== (condition.value ?? "") : !actual.includes(condition.value ?? "");
    });
  }
  return values.filter((value) => value !== undefined && value !== null).some((value) => {
    const actual = typeof value === "string" ? value : JSON.stringify(value);
    const expected = condition.value ?? "";
    if (condition.operator === "equals") return actual === expected;
    if (condition.operator === "not_equals") return actual !== expected;
    if (condition.operator === "contains") return actual.includes(expected);
    if (condition.operator === "not_contains") return !actual.includes(expected);
    if (condition.operator === "regex") { try { return new RegExp(expected).test(actual); } catch { return false; } }
    return false;
  });
}
