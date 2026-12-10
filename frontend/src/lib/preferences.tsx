import { createContext, useContext, useEffect, useMemo, useState, type ReactNode } from "react";
import { traditional } from "@/lib/traditional";

export type Locale = "en" | "zh-CN" | "zh-TW";
export type Theme = "light" | "dark";

const english: Record<string, string> = {
  "总览": "Overview",
  "请求记录": "Request logs",
  "服务设置": "Settings",
  "Mock 服务入口": "Mock service URL",
  "规则按列表顺序匹配": "Rules are matched in list order",
  "本地开发工具": "Local development tool",
  "服务已就绪": "Service is ready",
  "找不到这个页面": "Page not found",
  "返回总览": "Back to overview",
  "新建 Mock API": "New Mock API",
  "条件响应": "Response variants",
  "编辑 Mock API": "Edit Mock API",
  "管理 API": "Manage APIs",
  "先建立唯一的请求方法和路径，再为这个接口添加不同条件和响应。": "Create a unique method and path, then add conditional responses to the endpoint.",
  "导出": "Export",
  "导入": "Import",
  "新建 API": "New API",
  "搜索接口名称、路径或描述…": "Search endpoint name, path, or description…",
  "请求方法": "Method",
  "全部方法": "All methods",
  "启用状态": "Enabled",
  "全部状态": "All statuses",
  "已启用": "Enabled",
  "已停用": "Disabled",
  "批量删除": "Delete selected",
  "选择全部接口": "Select all endpoints",
  "接口": "Endpoint",
  "方法": "Method",
  "状态": "Status",
  "加载中…": "Loading…",
  "没有找到 API": "No APIs found",
  "调整筛选条件或创建一个接口。": "Adjust the filters or create an endpoint.",
  "已启用 / 总数": "enabled / total",
  "接口设置与条件响应": "Endpoint and response settings",
  "停用接口": "Disable endpoint",
  "启用接口": "Enable endpoint",
  "共 {count} 个接口。相同方法和规范化路径无法重复创建。": "{count} endpoints. Duplicate method and normalized path pairs are not allowed.",
  "加载接口失败": "Failed to load endpoints",
  "更新失败": "Update failed",
  "确定删除选中的 {count} 个接口及其条件响应吗？": "Delete {count} selected endpoints and their response variants?",
  "已删除 {count} 个接口": "Deleted {count} endpoints",
  "批量删除失败": "Bulk delete failed",
  "导入文件不能超过 25 MB": "Import file must be 25 MB or smaller",
  "已导入 {count} 个接口": "Imported {count} endpoints",
  "导入失败": "Import failed",
  "接口名称": "Endpoint name",
  "接口状态": "Endpoint status",
  "请求路径": "Request path",
  "描述（可选）": "Description (optional)",
  "用途或联调说明": "Purpose or integration notes",
  "支持 :id、* 单段通配符和 ** 多段通配符。路径尾部斜线会自动忽略。": "Supports :id, * for one path segment, and ** for multiple segments. Trailing slashes are ignored.",
  "接口设置": "Endpoint settings",
  "第一级定义唯一的请求方法和路径；条件与响应在下方单独管理。": "Define the unique method and path here; manage conditions and responses below.",
  "返回列表": "Back to list",
  "第一级 · 请求接口": "Level 1 · Endpoint",
  "每个请求方法和路径组合只能建立一个接口。相同接口的不同参数条件请添加为多个条件响应。": "Each method and path pair can have one endpoint. Add variants for different parameter conditions.",
  "删除接口": "Delete endpoint",
  "保存中…": "Saving…",
  "保存接口": "Save endpoint",
  "接口信息已更新": "Endpoint updated",
  "接口已创建": "Endpoint created",
  "接口已启用": "Endpoint enabled",
  "接口已停用": "Endpoint disabled",
  "接口已删除": "Endpoint deleted",
  "保存失败": "Save failed",
  "删除失败": "Delete failed",
  "删除接口后，其下所有条件响应和请求匹配配置都会一起删除。继续吗？": "Deleting this endpoint also deletes its response variants and matching rules. Continue?",
  "更新条件响应失败": "Failed to update response variants",
  "删除条件响应“{name}”？": "Delete response variant “{name}”?",
  "条件响应已删除": "Response variant deleted",
  "调整优先级失败": "Failed to reorder variants",
  "正在加载接口…": "Loading endpoint…",
  "第二级 · 条件响应": "Level 2 · Response variants",
  "同一接口下按顺序检查条件，使用第一条启用且匹配的响应。": "Conditions are checked in order; the first enabled match is used.",
  "添加条件响应": "Add response variant",
  "这个接口还没有条件响应": "This endpoint has no response variants yet",
  "添加一个响应后，接口即可返回 Mock 内容。": "Add a response so this endpoint can return mock data.",
  "添加第一个响应": "Add first response",
  "顺序": "Order",
  "匹配条件": "Match conditions",
  "响应": "Response",
  "上移": "Move up",
  "下移": "Move down",
  "优先": "Priority",
  "编辑": "Edit",
  "删除条件响应": "Delete response variant",
  "接口入口：": "Endpoint URL: ",
  "· 同一路径的多个条件响应依次匹配。": "· Variants for the same path are checked in order.",
  "无条件（默认响应）": "No conditions (default response)",
  "调整接口顺序": "Reorder endpoints",
  "接口已更新": "Endpoint updated",
  "条件响应已更新": "Response variant updated",
  "条件响应已添加": "Response variant added",
  "条件响应已启用": "Response variant enabled",
  "条件响应已停用": "Response variant disabled",
  "加载条件响应失败": "Failed to load response variant",
  "文件大小不能超过 5 MB": "File must be 5 MB or smaller",
  "正在加载条件响应…": "Loading response variant…",
  "找不到父级 API": "Parent API not found",
  "编辑条件响应": "Edit response variant",
  "第二级设置匹配条件以及命中后的响应内容。": "Set matching conditions and the response returned when they match.",
  "返回接口": "Back to endpoint",
  "所属接口": "Endpoint",
  "请求方法和路径在第一级接口中定义，这里只配置条件和响应。": "The method and path are defined on the endpoint. Configure conditions and responses here.",
  "条件响应信息": "Response variant details",
  "同一组内所有条件都要满足；无条件时作为默认响应。按接口页的优先级顺序检查。": "All conditions in a group must match. A variant without conditions is the default. Variants are checked in endpoint order.",
  "条件响应名称": "Variant name",
  "参与匹配": "Included in matching",
  "停用": "Disabled",
  "请求参数匹配": "Request parameter matching",
  "Query 和 Header 可以设置精确值、包含、正则或存在；JSON/XML Body 支持字段路径匹配。": "Query and headers support equals, contains, regex, or exists. JSON/XML bodies support field paths.",
  "查询参数": "Query parameters",
  "按 URL 查询参数名称匹配。": "Match URL query parameter names.",
  "参数名，例如 page": "Parameter name, e.g. page",
  "请求 Header": "Request headers",
  "Header 名称不区分大小写。": "Header names are case-insensitive.",
  "Header，例如 x-tenant": "Header, e.g. x-tenant",
  "请求 Body 字段": "Request body fields",
  "可不设置，或添加多个字段条件。": "Optional; add one or more field conditions.",
  "Body 条件": "Body conditions",
  "命中后的响应": "Response on match",
  "JSON/XML 会在保存前校验格式；Content-Type 默认根据类型自动设置。": "JSON/XML is validated before saving. Content-Type is set automatically by default.",
  "HTTP 状态码": "HTTP status",
  "响应类型": "Response type",
  "自动 Content-Type": "Automatic Content-Type",
  "文件 MIME 类型": "File MIME type",
  "响应文件": "Response file",
  "选择文件": "Choose file",
  "最大 5 MB，文件保存在 SQLite 中": "Max 5 MB. Files are stored in SQLite.",
  "响应体": "Response body",
  "响应体为空。": "Response body is empty.",
  "自定义响应 Header": "Custom response headers",
  "可覆盖自动 Content-Type。": "Can override the automatic Content-Type.",
  "添加 Header": "Add header",
  "Header 名称": "Header name",
  "Header 值": "Header value",
  "取消": "Cancel",
  "保存条件响应": "Save response variant",
  "添加条件": "Add condition",
  "等于": "Equals",
  "包含": "Contains",
  "正则匹配": "Matches regex",
  "存在": "Exists",
  "匹配路径": "Match path",
  "匹配方式": "Match type",
  "匹配值": "Match value",
  "正则表达式": "Regular expression",
  "移除条件": "Remove condition",
  "无条件时跳过这一组匹配。": "An empty group is skipped.",
  "API 接口总数": "Total endpoints",
  "累计请求": "Total requests",
  "最近 5,000 条请求记录": "Most recent 5,000 requests",
  "错误响应": "Error responses",
  "状态码 ≥ 400": "Status ≥ 400",
  "按接口创建顺序匹配路径，接口内按条件响应顺序检查": "Paths are checked in endpoint order, then variants in order",
  "最近请求": "Recent requests",
  "查看全部": "View all",
  "匹配规则": "Matched rule",
  "状态码": "Status code",
  "耗时": "Duration",
  "时间": "Time",
  "未匹配": "No match",
  "还没有请求记录": "No requests yet",
  "通过 Mock 入口发送请求后，记录会显示在这里。": "Requests sent to a mock endpoint will appear here.",
  "管理 Mock API": "Manage Mock APIs",
  "正在加载总览…": "Loading overview…",
  "查看 Mock 服务运行情况和最近收到的请求。": "View mock service status and recent requests.",
  "接口已启用 / 总数": "enabled / total",
  "{enabled} 个接口已启用 · {variants} 条条件响应": "{enabled} endpoints enabled · {variants} response variants",
  "刷新": "Refresh",
  "清空记录": "Clear logs",
  "查看已匹配与未匹配的调用，以及每次响应的状态和耗时。": "Review matched and unmatched calls, response status, and latency.",
  "搜索请求路径或匹配规则": "Search request path or matched rule",
  "按请求方法筛选": "Filter by request method",
  "按响应状态筛选": "Filter by response status",
  "成功（< 400）": "Success (< 400)",
  "错误（≥ 400）": "Error (≥ 400)",
  "请求时间": "Request time",
  "加载请求记录失败": "Failed to load request logs",
  "清空全部请求记录吗？规则不会受到影响。": "Clear all request logs? Rules will not be affected.",
  "请求记录已清空": "Request logs cleared",
  "清空失败": "Failed to clear logs",
  "复制请求路径": "Copy request path",
  "请求路径已复制": "Request path copied",
  "没有请求记录": "No request logs",
  "尝试调整筛选条件，或通过 Mock 服务入口发送请求。": "Adjust the filters or send a request to a mock endpoint.",
  "共 {count} 条记录": "{count} records",
  "上一页": "Previous",
  "第 {page} / {total} 页": "Page {page} of {total}",
  "下一页": "Next",
  "查看服务入口、环境变量和可用 API。环境变量通过部署配置注入。": "View service URLs, environment variables, and available APIs. Variables are supplied at deployment.",
  "运行配置": "Runtime configuration",
  "当前进程读取到的配置值。修改环境变量后重启服务。": "Values read by the current process. Restart the service after changing variables.",
  "变量": "Variable",
  "当前值": "Current value",
  "说明": "Description",
  "服务监听端口，启动时读取。": "Listening port, read at startup.",
  "服务监听地址；容器部署通常使用 0.0.0.0。": "Listening address; containers usually use 0.0.0.0.",
  "Mock 请求前缀。": "Mock request prefix.",
  "（根路径）": "(root path)",
  "应用部署子路径。前端打包时配置。": "Application subpath, configured when building the frontend.",
  "SQLite 文件位置。相对路径以应用工作目录为基准。": "SQLite file path. Relative paths use the application working directory.",
  "Mock 请求入口": "Mock endpoint",
  "所有未被管理界面或管理 API 占用的请求会根据方法、路径和条件匹配规则。": "Requests not used by the management UI or API are matched by method, path, and conditions.",
  "服务地址": "Service URL",
  "示例": "Example",
  "用途": "Purpose",
  "搜索列表或创建唯一的请求方法 + 路径接口。": "List/search or create an endpoint with a unique method and path.",
  "读取、更新或删除接口。": "Read, update, or delete an endpoint.",
  "给接口添加一条独立的条件响应和 Header。": "Add a conditional response and headers to an endpoint.",
  "读取、更新或删除条件响应。": "Read, update, or delete a response variant.",
  "按 ids 数组调整条件响应优先级。": "Reorder response variants using an ids array.",
  "导出接口及其全部条件响应。": "Export endpoints and all their response variants.",
  "导入接口和条件响应 JSON 集合。": "Import a JSON collection of endpoints and response variants.",
  "分页查看请求记录或清空记录。": "Page through request logs or clear them.",
  "总览统计和最近请求。": "Dashboard statistics and recent requests.",
  "服务与 SQLite 可用性检查。": "Check service and SQLite availability.",
  "匹配路径支持静态路径、:参数、* 单段通配符和 ** 多段通配符。请求 Body 最大 1 MB，响应文件最大 5 MB。未匹配请求返回 404，并记录在请求列表。": "Paths support literals, :parameters, * for one segment, and ** for multiple segments. Request bodies are limited to 1 MB and response files to 5 MB. Unmatched requests return 404 and appear in the logs.",
  "环境变量示例": "Environment variable example",
  "无需登录。管理 API 对当前服务可访问范围内的用户开放。": "No login is required. The management API is available to users who can access this service.",
  "语言": "Language",
  "主题": "Theme",
  "切换到深色模式": "Switch to dark mode",
  "切换到浅色模式": "Switch to light mode",
  "已选 {count} 个接口": "{count} endpoints selected",
  "操作": "Actions", "删除 Header": "Remove header",
};

type Preferences = {
  locale: Locale;
  setLocale: (locale: Locale) => void;
  theme: Theme;
  toggleTheme: () => void;
  t: (message: string, values?: Record<string, string | number>) => string;
  dateLocale: string;
};

const PreferencesContext = createContext<Preferences | null>(null);

function readLocale(): Locale {
  const value = window.localStorage.getItem("mock-api-locale");
  return value === "en" || value === "zh-TW" ? value : "zh-CN";
}

function readTheme(): Theme {
  return window.localStorage.getItem("mock-api-theme") === "dark" ? "dark" : "light";
}

function interpolate(message: string, values?: Record<string, string | number>) {
  return values ? message.replace(/\{(\w+)\}/g, (_, key: string) => String(values[key] ?? `{${key}}`)) : message;
}

export function PreferencesProvider({ children }: { children: ReactNode }) {
  const [locale, setLocale] = useState<Locale>(readLocale);
  const [theme, setTheme] = useState<Theme>(readTheme);

  useEffect(() => {
    window.localStorage.setItem("mock-api-locale", locale);
    document.documentElement.lang = locale;
  }, [locale]);

  useEffect(() => {
    document.documentElement.classList.toggle("dark", theme === "dark");
    document.documentElement.style.colorScheme = theme;
    window.localStorage.setItem("mock-api-theme", theme);
  }, [theme]);

  const value = useMemo<Preferences>(() => ({
    locale,
    setLocale,
    theme,
    toggleTheme: () => setTheme((current) => current === "light" ? "dark" : "light"),
    t: (message, values) => {
      const localized = locale === "en" ? english[message] ?? message : locale === "zh-TW" ? traditional[message] ?? message : message;
      return interpolate(localized, values);
    },
    dateLocale: locale === "en" ? "en-US" : locale === "zh-TW" ? "zh-TW" : "zh-CN",
  }), [locale, theme]);

  return <PreferencesContext.Provider value={value}>{children}</PreferencesContext.Provider>;
}

export function usePreferences() {
  const value = useContext(PreferencesContext);
  if (!value) throw new Error("usePreferences must be used inside PreferencesProvider");
  return value;
}
