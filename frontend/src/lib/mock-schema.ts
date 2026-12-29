import { z } from "zod";
import { XMLValidator } from "fast-xml-parser";

const condition = z.object({
  key: z.string().trim().min(1, "匹配路径不能为空").max(500),
  operator: z.enum(["equals", "not_equals", "contains", "not_contains", "exists", "not_exists", "regex"]),
  value: z.string().max(2000).optional(),
}).superRefine((item, context) => {
  if (item.operator !== "exists" && item.operator !== "not_exists" && item.value === undefined) context.addIssue({ code: "custom", path: ["value"], message: "此匹配方式需要填写匹配值" });
});

export const endpointSchema = z.object({
  name: z.string().trim().min(1, "请输入 API 名称").max(100),
  description: z.string().max(500).default(""),
  enabled: z.boolean().default(true),
  method: z.enum(["ANY", "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"]),
  path: z.string().trim().startsWith("/", "路径必须以 / 开头").max(500).refine((path) => !/[?#]/.test(path), "路径中不能包含查询参数或片段").transform((path) => {
    const normalized = path.replace(/\/{2,}/g, "/");
    return normalized.length > 1 ? normalized.replace(/\/+$/, "") : normalized;
  }),
});

export const variantSchema = z.object({
  name: z.string().trim().min(1, "请输入条件响应名称").max(100),
  enabled: z.boolean().default(true),
  query: z.array(condition).max(50).default([]),
  headers: z.array(condition).max(50).default([]),
  bodyFormat: z.enum(["json", "xml"]).default("json"),
  body: z.array(condition).max(50).default([]),
  status: z.number().int().min(200).max(599),
  delayMs: z.number().int().min(0).max(60_000).default(0),
  responseType: z.enum(["json", "xml", "text", "file", "empty"]),
  responseBody: z.string().max(7_000_000).default(""),
  responseHeaders: z.record(z.string().max(256), z.string().max(8192)).default({}),
}).superRefine((rule, context) => {
  if (rule.responseType === "json" && rule.responseBody) {
    try { JSON.parse(rule.responseBody); } catch { context.addIssue({ code: "custom", path: ["responseBody"], message: "JSON 响应体格式无效" }); }
  }
  if (rule.responseType === "xml" && rule.responseBody && XMLValidator.validate(rule.responseBody) !== true) {
    context.addIssue({ code: "custom", path: ["responseBody"], message: "XML 响应体格式无效" });
  }
  if (rule.responseType === "file" && rule.responseBody) {
    try {
      const file = JSON.parse(rule.responseBody) as { name?: unknown; mimeType?: unknown; data?: unknown };
      if (typeof file.name !== "string" || file.name.length > 255 || /[\r\n]/.test(file.name) || typeof file.mimeType !== "string" || file.mimeType.length > 256 || typeof file.data !== "string" || !/^(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?$/.test(file.data)) throw new Error();
      new Headers([["content-type", file.mimeType]]);
    } catch { context.addIssue({ code: "custom", path: ["responseBody"], message: "请先上传有效的响应文件" }); }
  }
  Object.entries(rule.responseHeaders).forEach(([name, value]) => {
    try { new Headers([[name, value]]); } catch { context.addIssue({ code: "custom", path: ["responseHeaders"], message: `响应 Header 无效：${name}` }); }
  });
  [...rule.query, ...rule.headers, ...rule.body].forEach((item) => {
    if (item.operator === "regex" && item.value) {
      try { new RegExp(item.value); } catch { context.addIssue({ code: "custom", message: `正则表达式无效：${item.key}` }); }
    }
  });
});

export const endpointBundleSchema = endpointSchema.extend({ variants: z.array(variantSchema).max(500) });

export type EndpointInput = z.infer<typeof endpointSchema>;
export type VariantInput = z.infer<typeof variantSchema>;
export type EndpointBundleInput = z.infer<typeof endpointBundleSchema>;
