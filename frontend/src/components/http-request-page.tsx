import { useEffect, useMemo, useRef, useState, type ComponentProps, type CSSProperties, type KeyboardEvent, type PointerEvent } from "react";
import { Combobox as BaseCombobox } from "@base-ui/react/combobox";
import { Tooltip as BaseTooltip } from "@base-ui/react/tooltip";
import { Link, useNavigate } from "react-router-dom";
import { Activity, ArrowLeft, Braces, Check, Copy, Download, FilePlus2, FolderPlus, History, PanelLeft, Pencil, Plus, Save, Send, Settings2, Trash2, X } from "lucide-react";
import { toast } from "sonner";
import { api } from "@/lib/client-api";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Textarea } from "@/components/ui/textarea";
import { usePreferences } from "@/lib/preferences";
import { ConfirmDialog, PromptDialog } from "@/components/managed-dialog";

type Pair = { id: string; enabled: boolean; key: string; value: string; description: string };
type AuthType = "none" | "bearer" | "basic" | "api-key";
type Draft = { name: string; method: string; url: string; params: Pair[]; headers: Pair[]; auth: AuthType; authValue: string; authPassword: string; apiKeyName: string; apiKeyValue: string; apiKeyLocation: "header" | "query"; bodyMode: "none" | "json" | "xml" | "text" | "form-urlencoded" | "form-data" | "binary"; body: string; bodyFileName: string; formParams: Pair[] };
type SavedRequest = Draft & { id: string; savedAt: string; folderPath?: string };
type Collection = { id: string; name: string; requests: SavedRequest[] };
type Environment = { id: string; name: string; variables: Pair[] };
type Project = { id: string; name: string };
type ResponseData = { status: number; statusText: string; headers: Record<string, string>; durationMs: number; size: number; body: string; truncated: boolean; finalUrl: string };
type HistoryEntry = { id: string; request: Draft; response: ResponseData; createdAt: string };
type RequestTab = { id: string; request: Draft; response: ResponseData | null; savedRef?: { collectionId: string; requestId: string }; sourceHistoryId?: string };
type ImportedItem = { name?: string; request?: { method?: string; url?: string | { raw?: string; query?: Array<{ key?: string; value?: string; disabled?: boolean; description?: string }> }; header?: Array<{ key?: string; value?: string; disabled?: boolean; description?: string }>; auth?: { type?: string; bearer?: Array<{ key?: string; value?: string }>; basic?: Array<{ key?: string; value?: string }>; apikey?: Array<{ key?: string; value?: string; in?: string }> }; body?: { mode?: string; raw?: string; file?: { src?: string }; urlencoded?: Array<{ key?: string; value?: string; disabled?: boolean; description?: string }>; formdata?: Array<{ key?: string; value?: string; disabled?: boolean; description?: string; type?: string }>; options?: { raw?: { language?: string } } } }; item?: ImportedItem[] };
type PostmanNode = { name: string; item?: PostmanNode[]; request?: unknown };

const methods = ["GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "TRACE", "CONNECT"];
const commonHeaders = [
  "Accept", "Accept-CH", "Accept-Encoding", "Accept-Language", "Accept-Patch", "Accept-Post", "Accept-Ranges", "Access-Control-Allow-Credentials", "Access-Control-Allow-Headers", "Access-Control-Allow-Methods", "Access-Control-Allow-Origin", "Access-Control-Expose-Headers", "Access-Control-Max-Age", "Access-Control-Request-Headers", "Access-Control-Request-Method", "Authorization", "Cache-Control", "Connection", "Content-Disposition", "Content-Encoding", "Content-Language", "Content-Length", "Content-Location", "Content-Range", "Content-Security-Policy", "Content-Type", "Cookie", "DNT", "ETag", "Expect", "Forwarded", "Host", "If-Match", "If-Modified-Since", "If-None-Match", "If-Range", "If-Unmodified-Since", "Keep-Alive", "Max-Forwards", "Origin", "Pragma", "Prefer", "Priority", "Proxy-Authorization", "Range", "Referer", "Retry-After", "Sec-Fetch-Dest", "Sec-Fetch-Mode", "Sec-Fetch-Site", "Sec-Fetch-User", "TE", "Trailer", "Transfer-Encoding", "Upgrade", "User-Agent", "Vary", "Via", "Warning", "X-API-Key", "X-Forwarded-For", "X-Forwarded-Host", "X-Forwarded-Proto", "X-Request-ID", "X-Requested-With", "X-Correlation-ID",
];
const commonHeaderValues: Record<string, string[]> = {
  accept: ["*/*", "application/json", "application/xml", "text/plain", "text/html", "application/pdf", "image/avif,image/webp,image/apng,image/svg+xml,image/*,*/*;q=0.8"],
  "accept-encoding": ["gzip, deflate, br", "gzip, deflate", "identity"],
  "accept-language": ["en-US,en;q=0.9", "zh-CN,zh;q=0.9,en;q=0.8", "zh-TW,zh;q=0.9,en;q=0.8"],
  "accept-patch": ["application/json", "application/xml", "application/merge-patch+json", "application/json-patch+json"],
  "accept-post": ["application/json", "application/xml", "application/x-www-form-urlencoded", "multipart/form-data"],
  "accept-ranges": ["bytes", "none"],
  authorization: ["Bearer ", "Basic ", "Digest ", "Token "],
  "cache-control": ["no-cache", "no-store", "max-age=0", "max-age=3600", "public, max-age=86400", "private, no-cache"],
  connection: ["keep-alive", "close"],
  "content-disposition": ["form-data; name=\"file\"", "attachment", "inline"],
  "content-encoding": ["gzip", "br", "deflate", "identity"],
  "content-language": ["en", "en-US", "zh-CN", "zh-TW"],
  "content-range": ["bytes 0-999/1000", "bytes */1000"],
  "content-type": ["application/json", "application/json; charset=utf-8", "application/xml", "application/xml; charset=utf-8", "text/plain; charset=utf-8", "text/html; charset=utf-8", "text/css; charset=utf-8", "text/csv; charset=utf-8", "application/x-www-form-urlencoded", "multipart/form-data", "application/octet-stream", "application/pdf", "application/zip", "application/graphql"],
  dnt: ["1", "0"],
  expect: ["100-continue"],
  "if-match": ["*", "\"etag-value\""],
  "if-none-match": ["*", "\"etag-value\""],
  "if-range": ["\"etag-value\""],
  "keep-alive": ["timeout=5, max=1000"],
  origin: ["https://example.com", "http://localhost:3000"],
  pragma: ["no-cache"],
  prefer: ["return=minimal", "return=representation", "respond-async", "wait=10"],
  priority: ["u=0", "u=1", "u=1, i"],
  range: ["bytes=0-", "bytes=0-1023", "bytes=-500"],
  referer: ["https://example.com/"],
  "sec-fetch-dest": ["document", "empty", "image", "script", "style"],
  "sec-fetch-mode": ["cors", "navigate", "no-cors", "same-origin"],
  "sec-fetch-site": ["cross-site", "same-origin", "same-site", "none"],
  "sec-fetch-user": ["?1"],
  te: ["trailers"],
  trailer: ["Expires", "Content-MD5"],
  "transfer-encoding": ["chunked"],
  upgrade: ["websocket", "h2c"],
  vary: ["Accept", "Accept-Encoding", "Origin", "*"],
  "x-requested-with": ["XMLHttpRequest"],
  "access-control-allow-credentials": ["true", "false"],
  "access-control-allow-headers": ["Content-Type, Authorization", "*"],
  "access-control-allow-methods": ["GET, POST, PUT, PATCH, DELETE, OPTIONS", "GET, POST, OPTIONS", "*"],
  "access-control-allow-origin": ["*", "https://example.com", "http://localhost:3000"],
  "access-control-expose-headers": ["Content-Length, X-Request-ID", "*"],
  "access-control-max-age": ["600", "3600", "86400"],
  "access-control-request-headers": ["content-type, authorization"],
  "access-control-request-method": ["GET", "POST", "PUT", "PATCH", "DELETE"],
};
const labels = {
  en: { collections: "Collections", history: "History", newRequest: "New request", newCollection: "New collection", emptyCollections: "Save requests into collections to keep them organized.", emptyHistory: "Sent requests will appear here.", emptyRows: "No rows yet. Add a row to get started.", method: "Method", customMethod: "Custom method", url: "Enter request URL", send: "Send", sending: "Sendingâ€¦", save: "Save", copyCurl: "Copy as cURL", params: "Params", headers: "Headers", auth: "Authorization", body: "Body", none: "None", bearer: "Bearer token", basic: "Basic auth", apiKey: "API key", username: "Username", password: "Password", token: "Token", key: "Key", value: "Value", description: "Description", add: "Add", rawJson: "JSON", rawXml: "XML", rawText: "Text", binary: "Binary (file)", chooseFile: "Choose file", noFile: "No file selected", fileRequired: "Choose a file for the binary request body", noBody: "This request does not have a body.", response: "Response", responseBody: "Body", responseHeaders: "Headers", pretty: "Pretty", raw: "Raw", noResponse: "Send a request to see the response.", status: "Status", time: "Time", size: "Size", copy: "Copy response", deleteCollection: "Delete collection", createCollectionPrompt: "Collection name", saveRequestPrompt: "Request name", selectCollection: "Select a collection", confirmDelete: "Delete this collection and its saved requests?", requestFailed: "Request failed", saved: "Request saved", created: "Collection created", deleted: "Collection deleted", noCollections: "Create a collection first", import: "Import collection", export: "Export collection", rawHeaders: "Response headers", requestTab: "Request", remove: "Remove", query: "Query parameters", close: "Close tab", variableHint: "Variables like {{baseUrl}} are supported in URL and values.", truncated: "Response body truncated at 20 MB", loadFailed: "Could not load saved request data", urlInvalid: "Enter a valid URL", collectionImported: "Collection imported", requestBody: "Request body", responseEmpty: "Empty response body", addHeader: "Add header", addParam: "Add parameter", search: "Filter collections" },
  "zh-CN": { collections: "集合", history: "历史记录", newRequest: "新建请求", newCollection: "新建集合", emptyCollections: "将请求保存到集合中，方便整理和复用。", emptyHistory: "发送过的请求会显示在这里。", emptyRows: "还没有数据行，点击添加开始填写。", method: "方法", customMethod: "自定义方法", url: "输入请求 URL", send: "发送", sending: "发送中…", save: "保存", copyCurl: "复制为 cURL", params: "参数", headers: "请求头", auth: "授权", body: "请求体", none: "无", bearer: "Bearer 令牌", basic: "Basic 认证", apiKey: "API 密钥", username: "用户名", password: "密码", token: "令牌", key: "键", value: "值", description: "说明", add: "添加", rawJson: "JSON", rawXml: "XML", rawText: "文本", binary: "二进制（文件）", chooseFile: "选择文件", noFile: "未选择文件", fileRequired: "请先选择作为二进制请求体的文件", noBody: "此请求没有请求体。", response: "响应", responseBody: "响应体", responseHeaders: "响应头", pretty: "格式化", raw: "原始", noResponse: "发送请求后查看响应。", status: "状态", time: "耗时", size: "大小", copy: "复制响应", deleteCollection: "删除集合", createCollectionPrompt: "集合名称", saveRequestPrompt: "请求名称", selectCollection: "选择集合", confirmDelete: "删除此集合及其中保存的请求？", requestFailed: "请求失败", saved: "请求已保存", created: "集合已创建", deleted: "集合已删除", noCollections: "请先创建集合", import: "导入集合", export: "导出集合", rawHeaders: "响应头", requestTab: "请求", remove: "移除", query: "查询参数", close: "关闭标签", variableHint: "URL 和参数值支持 {{baseUrl}} 这样的变量。", truncated: "响应体已截断（上限 20 MB）", loadFailed: "无法加载已保存的请求数据", urlInvalid: "请输入有效 URL", collectionImported: "集合已导入", requestBody: "请求体", responseEmpty: "响应体为空", addHeader: "添加请求头", addParam: "添加参数", search: "筛选集合" },
  "zh-TW": { collections: "集合", history: "歷史記錄", newRequest: "新增請求", newCollection: "新增集合", emptyCollections: "將請求儲存至集合，方便整理和重複使用。", emptyHistory: "已傳送的請求會顯示在這裡。", emptyRows: "目前沒有資料列，新增一列即可開始。", method: "方法", customMethod: "自訂方法", url: "輸入請求 URL", send: "傳送", sending: "傳送中…", save: "儲存", copyCurl: "複製為 cURL", params: "參數", headers: "請求標頭", auth: "授權", body: "請求本文", none: "無", bearer: "Bearer 權杖", basic: "Basic 驗證", apiKey: "API 金鑰", username: "使用者名稱", password: "密碼", token: "權杖", key: "鍵", value: "值", description: "說明", add: "新增", rawJson: "JSON", rawXml: "XML", rawText: "文字", binary: "二進位（檔案）", chooseFile: "選擇檔案", noFile: "未選擇檔案", fileRequired: "請先選擇作為二進位請求本文的檔案", noBody: "此請求沒有本文。", response: "回應", responseBody: "回應本文", responseHeaders: "回應標頭", pretty: "格式化", raw: "原始", noResponse: "傳送請求後即可查看回應。", status: "狀態", time: "耗時", size: "大小", copy: "複製回應", deleteCollection: "刪除集合", createCollectionPrompt: "集合名稱", saveRequestPrompt: "請求名稱", selectCollection: "選取集合", confirmDelete: "刪除此集合及其中儲存的請求？", requestFailed: "請求失敗", saved: "請求已儲存", created: "集合已建立", deleted: "集合已刪除", noCollections: "請先建立集合", import: "匯入集合", export: "匯出集合", rawHeaders: "回應標頭", requestTab: "請求", remove: "移除", query: "查詢參數", close: "關閉分頁", variableHint: "URL 和參數值支援 {{baseUrl}} 這類變數。", truncated: "回應本文已截斷（上限 20 MB）", loadFailed: "無法載入已儲存的請求資料", urlInvalid: "請輸入有效 URL", collectionImported: "集合已匯入", requestBody: "請求本文", responseEmpty: "回應本文為空", addHeader: "新增標頭", addParam: "新增參數", search: "篩選集合" },
} as const;
type Labels = { [Key in keyof typeof labels.en]: string };

function makeId() { return globalThis.crypto?.randomUUID?.() ?? `${Date.now()}-${Math.random().toString(36).slice(2)}`; }
function emptyPair(): Pair { return { id: makeId(), enabled: true, key: "", value: "", description: "" }; }
function newDraft(name = "New Request"): Draft { return { name, method: "GET", url: "", params: [], headers: [], auth: "none", authValue: "", authPassword: "", apiKeyName: "", apiKeyValue: "", apiKeyLocation: "header", bodyMode: "none", body: "", bodyFileName: "", formParams: [] }; }
function uniqueRequestTabs(tabs: RequestTab[]) {
  const seen = new Set<string>();
  return tabs.filter((tab) => {
    const identity = tab.savedRef ? `saved:${tab.savedRef.collectionId}:${tab.savedRef.requestId}` : tab.sourceHistoryId ? `history:${tab.sourceHistoryId}` : undefined;
    if (!identity) return true;
    if (seen.has(identity)) return false;
    seen.add(identity);
    return true;
  });
}
function arrayBufferToBase64(buffer: ArrayBuffer) {
  const bytes = new Uint8Array(buffer);
  let binary = "";
  for (let offset = 0; offset < bytes.length; offset += 0x8000) binary += String.fromCharCode(...bytes.subarray(offset, offset + 0x8000));
  return btoa(binary);
}
function localData<T>(key: string, fallback: T): T {
  try { const value = localStorage.getItem(`http-request:${key}`); if (value == null) return fallback; try { return JSON.parse(value) as T; } catch { return value as T; } }
  catch { return fallback; }
}
function saveLocal(key: string, value: unknown) { try { localStorage.setItem(`http-request:${key}`, typeof value === "string" ? value : JSON.stringify(value)); } catch { /* Keep this workspace usable if storage is unavailable. */ } }
function projectLocalKey(projectId: string, key: string) { return `project:${projectId}:${key}`; }
function loadProjects(): Project[] {
  const saved = localData<Project[]>("projects", []);
  if (saved.length) return saved;
  const project = { id: makeId(), name: "Default project" };
  try {
    for (const key of ["collections", "history", "tabs", "active-tab", "environments", "active-environment", "variables"]) {
      const oldValue = localStorage.getItem(`http-request:${key}`);
      if (oldValue !== null) localStorage.setItem(`http-request:${projectLocalKey(project.id, key)}`, oldValue);
    }
  } catch { /* Browser storage may be unavailable. */ }
  saveLocal("projects", [project]);
  saveLocal("active-project", project.id);
  return [project];
}
function loadEnvironments(projectId = ""): Environment[] {
  const key = (name: string) => projectId ? projectLocalKey(projectId, name) : name;
  const saved = localData<Environment[]>(key("environments"), []);
  if (saved.length) return saved;
  const legacy = localData<string>(key("variables"), "");
  const variables = legacy.split(/\r?\n/).map((line) => line.trim()).filter((line) => line && !line.startsWith("#") && line.includes("=")).map((line) => { const index = line.indexOf("="); return { ...emptyPair(), key: line.slice(0, index).trim(), value: line.slice(index + 1).trim() }; });
  const environment = { id: makeId(), name: "Development", variables };
  saveLocal(key("environments"), [environment]);
  saveLocal(key("active-environment"), environment.id);
  return [environment];
}
function interpolate(value: string, variables: Record<string, string>) { return value.replace(/\{\{\s*([^}]+?)\s*\}\}/g, (match, key: string) => variables[key] ?? match); }
function variableFieldHint(value: string, variables: Record<string, string>, missingLabel: string) {
  const matches = [...value.matchAll(/\{\{\s*([^}]+?)\s*\}\}/g)];
  if (!matches.length) return { title: undefined, missing: false };
  const details = [...new Set(matches.map((match) => match[1].trim()))].map((name) => Object.hasOwn(variables, name) ? `{{${name}}} = ${variables[name]}` : `{{${name}}}: ${missingLabel}`);
  return { title: details.join("\n"), missing: matches.some((match) => !Object.hasOwn(variables, match[1].trim())) };
}
function VariableHint({ content, className, children }: { content?: string; className: string; children: React.ReactNode }) {
  return <BaseTooltip.Root disabled={!content}>
    <BaseTooltip.Trigger render={<span />} className={className} delay={250} closeOnClick={false} tabIndex={-1}>
      {children}
    </BaseTooltip.Trigger>
    {content && <BaseTooltip.Portal>
      <BaseTooltip.Positioner side="bottom" align="start" sideOffset={6} className="z-[60]">
        <BaseTooltip.Popup className="max-w-[min(32rem,calc(100vw-2rem))] whitespace-pre-wrap break-words rounded-md border bg-popover px-3 py-2 font-mono text-xs text-popover-foreground shadow-md">
          {content}
        </BaseTooltip.Popup>
      </BaseTooltip.Positioner>
    </BaseTooltip.Portal>}
  </BaseTooltip.Root>;
}
function VariableText({ value, variables }: { value: string; variables: Record<string, string> }) {
  const parts = [...value.matchAll(/\{\{\s*([^}]+?)\s*\}\}/g)];
  if (!parts.length) return <span className="text-transparent">{value}</span>;
  const nodes: React.ReactNode[] = [];
  let cursor = 0;
  for (const match of parts) {
    const index = match.index ?? 0;
    if (index > cursor) nodes.push(<span key={`text-${cursor}`} className="text-transparent">{value.slice(cursor, index)}</span>);
    const name = match[1].trim();
    const configured = Object.hasOwn(variables, name);
    nodes.push(<span key={`var-${index}`} className={configured ? "rounded-sm bg-sky-100/80 text-sky-800 dark:bg-sky-950 dark:text-sky-200" : "rounded-sm bg-amber-100/90 text-amber-900 dark:bg-amber-950 dark:text-amber-200"}>{match[0]}</span>);
    cursor = index + match[0].length;
  }
  if (cursor < value.length) nodes.push(<span key={`text-${cursor}`} className="text-transparent">{value.slice(cursor)}</span>);
  return <>{nodes}</>;
}
function VariableInput({ value, variables, missingVariableLabel, className, onScroll, ...props }: Omit<ComponentProps<"input">, "value"> & { value: string; variables: Record<string, string>; missingVariableLabel: string }) {
  const [scrollLeft, setScrollLeft] = useState(0);
  const hint = variableFieldHint(value, variables, missingVariableLabel);
  return <VariableHint content={hint.title} className="relative block min-w-0 flex-1">
    <Input {...props} value={value} title={undefined} onScroll={(event) => { setScrollLeft(event.currentTarget.scrollLeft); onScroll?.(event); }} className={`${className ?? ""} ${hint.title ? "caret-foreground" : ""}`} />
    {hint.title && <span aria-hidden="true" className={`pointer-events-none absolute inset-0 z-10 flex items-center overflow-hidden whitespace-pre px-2.5 py-1 text-base md:text-sm ${className ?? ""}`} style={{ transform: `translateX(${-scrollLeft}px)` }}><VariableText value={value} variables={variables} /></span>}
  </VariableHint>;
}
function VariableTextarea({ value, variables, missingVariableLabel, className, onScroll, ...props }: Omit<ComponentProps<"textarea">, "value"> & { value: string; variables: Record<string, string>; missingVariableLabel: string }) {
  const [scroll, setScroll] = useState({ left: 0, top: 0 });
  const hint = variableFieldHint(value, variables, missingVariableLabel);
  return <VariableHint content={hint.title} className="relative block min-w-0">
    <Textarea {...props} value={value} title={undefined} onScroll={(event) => { setScroll({ left: event.currentTarget.scrollLeft, top: event.currentTarget.scrollTop }); onScroll?.(event); }} className={`${className ?? ""} ${hint.title ? "caret-foreground" : ""}`} />
    {hint.title && <span aria-hidden="true" className={`pointer-events-none absolute inset-0 z-10 overflow-hidden whitespace-pre-wrap break-words px-2.5 py-2 text-base md:text-sm ${className ?? ""}`} style={{ transform: `translate(${-scroll.left}px, ${-scroll.top}px)` }}><VariableText value={value} variables={variables} /></span>}
  </VariableHint>;
}
function splitUrlQuery(value: string, existing: Pair[]) {
  const hashAt = value.indexOf("#");
  const beforeHash = hashAt < 0 ? value : value.slice(0, hashAt);
  const hash = hashAt < 0 ? "" : value.slice(hashAt);
  const queryAt = beforeHash.indexOf("?");
  if (queryAt < 0) return { url: value, params: existing };
  const query = new URLSearchParams(beforeHash.slice(queryAt + 1));
  const used = new Set<string>();
  const params = [...query.entries()].map(([key, itemValue]) => {
    const match = existing.find((item) => !used.has(item.id) && item.key === key && item.value === itemValue);
    if (match) { used.add(match.id); return match; }
    return { ...emptyPair(), key, value: itemValue };
  });
  return { url: `${beforeHash.slice(0, queryAt)}${hash}`, params };
}
function prettyBody(body: string, contentType: string) {
  if (!body || !/json/i.test(contentType)) return body;
  try { return JSON.stringify(JSON.parse(body), null, 2); } catch { return body; }
}
function flattenImported(items: ImportedItem[], parent = ""): Array<{ name: string; folderPath: string; request: NonNullable<ImportedItem["request"]> }> {
  return items.flatMap((item) => {
    const folderPath = [parent, item.name].filter(Boolean).join(" / ");
    return [...(item.request ? [{ name: item.name || "Imported request", folderPath: parent, request: item.request }] : []), ...(item.item ? flattenImported(item.item, folderPath) : [])];
  });
}
function toPostmanItem(request: SavedRequest) {
  const auth = request.auth === "bearer" ? { type: "bearer", bearer: [{ key: "token", value: request.authValue, type: "string" }] }
    : request.auth === "basic" ? { type: "basic", basic: [{ key: "username", value: request.authValue, type: "string" }, { key: "password", value: request.authPassword, type: "string" }] }
      : request.auth === "api-key" ? { type: "apikey", apikey: [{ key: "key", value: request.apiKeyName, type: "string" }, { key: "value", value: request.apiKeyValue, type: "string" }, { key: "in", value: request.apiKeyLocation, type: "string" }] }
        : { type: "noauth" };
  const body = request.bodyMode === "none" ? undefined : request.bodyMode === "binary"
    ? { mode: "file", file: { src: request.bodyFileName } }
    : request.bodyMode === "form-data"
    ? { mode: "formdata", formdata: request.formParams.map((item) => ({ key: item.key, value: item.value, description: item.description, disabled: !item.enabled, type: "text" })) }
    : request.bodyMode === "form-urlencoded"
    ? { mode: "urlencoded", urlencoded: request.formParams.map((item) => ({ key: item.key, value: item.value, description: item.description, disabled: !item.enabled })) }
    : { mode: "raw", raw: request.body, options: { raw: { language: request.bodyMode === "json" ? "json" : request.bodyMode === "xml" ? "xml" : "text" } } };
  return { name: request.name, request: { method: request.method, header: request.headers.map((item) => ({ key: item.key, value: item.value, description: item.description, disabled: !item.enabled })), url: { raw: request.url, query: request.params.map((item) => ({ key: item.key, value: item.value, description: item.description, disabled: !item.enabled })) }, auth, ...(body ? { body } : {}) } };
}
function toPostmanTree(requests: SavedRequest[]): PostmanNode[] {
  const root: PostmanNode[] = [];
  for (const request of requests) {
    let nodes = root;
    for (const folderName of (request.folderPath || "").split("/").map((part) => part.trim()).filter(Boolean)) {
      let folder = nodes.find((node) => node.name === folderName && node.item);
      if (!folder) { folder = { name: folderName, item: [] }; nodes.push(folder); }
      nodes = folder.item!;
    }
    nodes.push(toPostmanItem(request));
  }
  return root;
}
function formatBytes(size: number) { return size < 1024 ? `${size} B` : size < 1024 * 1024 ? `${(size / 1024).toFixed(1)} KB` : `${(size / 1024 / 1024).toFixed(2)} MB`; }

function ProjectLayout({ children }: { children: (projectId: string) => React.ReactNode }) {
  const { locale } = usePreferences();
  const [projects, setProjects] = useState<Project[]>(loadProjects);
  const [activeId, setActiveId] = useState(() => localData<string>("active-project", ""));
  const [projectPrompt, setProjectPrompt] = useState<{ mode: "create" | "rename"; projectId?: string; initialValue: string } | null>(null);
  const activeProject = projects.find((project) => project.id === activeId) ?? projects[0];
  const projectLabel = locale === "zh-CN" ? "项目" : locale === "zh-TW" ? "專案" : "Projects";
  const addProjectLabel = locale === "zh-CN" ? "新建项目" : locale === "zh-TW" ? "新增專案" : "New project";
  const renameProjectLabel = locale === "zh-CN" ? "重命名项目" : locale === "zh-TW" ? "重新命名專案" : "Rename project";

  useEffect(() => { if (activeProject && activeId !== activeProject.id) { setActiveId(activeProject.id); saveLocal("active-project", activeProject.id); } }, [activeProject, activeId]);

  function saveProjectName(name: string) {
    if (!projectPrompt || !name.trim()) return;
    if (projectPrompt.mode === "create") {
      const project = { id: makeId(), name: name.trim() };
      const next = [...projects, project]; setProjects(next); saveLocal("projects", next); setActiveId(project.id); saveLocal("active-project", project.id);
    } else {
      const next = projects.map((project) => project.id === projectPrompt.projectId ? { ...project, name: name.trim() } : project);
      setProjects(next); saveLocal("projects", next);
    }
    setProjectPrompt(null);
  }

  function projectList(mobile = false) {
    return <>
      {projects.map((project) => <div key={project.id} className={`group flex min-w-0 items-center rounded-md ${project.id === activeProject?.id ? "bg-accent text-accent-foreground" : "hover:bg-accent"}`}>
        <button type="button" className={`min-w-0 flex-1 truncate text-left text-sm ${mobile ? "px-3 py-2" : "px-3 py-2"}`} onClick={() => { setActiveId(project.id); saveLocal("active-project", project.id); }}>{project.name}</button>
        {!mobile && <Button size="icon-xs" variant="ghost" className="mr-1 opacity-0 group-hover:opacity-100" aria-label={`${renameProjectLabel}: ${project.name}`} title={renameProjectLabel} onClick={() => setProjectPrompt({ mode: "rename", projectId: project.id, initialValue: project.name })}><Pencil /></Button>}
      </div>)}
    </>;
  }

  if (!activeProject) return null;
  return <div className="flex min-h-0 min-w-0 flex-1 flex-col md:flex-row">
    <aside className="hidden w-52 shrink-0 flex-col border-r bg-muted/20 p-3 md:flex">
      <div className="mb-2 flex h-9 items-center justify-between px-2"><h2 className="text-xs font-semibold uppercase tracking-wide text-muted-foreground">{projectLabel}</h2><Button size="icon-xs" variant="ghost" aria-label={addProjectLabel} title={addProjectLabel} onClick={() => setProjectPrompt({ mode: "create", initialValue: "" })}><Plus /></Button></div>
      <nav aria-label={projectLabel} className="min-h-0 flex-1 space-y-1 overflow-y-auto">{projectList()}</nav>
    </aside>
    <div className="flex min-h-0 min-w-0 flex-1 flex-col">
      <nav aria-label={projectLabel} className="flex shrink-0 items-center gap-1 overflow-x-auto border-b bg-muted/20 p-2 md:hidden">{projectList(true)}<Button size="icon" variant="ghost" aria-label={addProjectLabel} title={addProjectLabel} onClick={() => setProjectPrompt({ mode: "create", initialValue: "" })}><Plus /></Button></nav>
      <div className="flex min-h-0 min-w-0 flex-1">{children(activeProject.id)}</div>
    </div>
    <PromptDialog open={Boolean(projectPrompt)} onOpenChange={(open) => { if (!open) setProjectPrompt(null); }} title={projectPrompt?.mode === "create" ? addProjectLabel : renameProjectLabel} initialValue={projectPrompt?.initialValue ?? ""} submitLabel={locale === "zh-CN" ? "保存" : locale === "zh-TW" ? "儲存" : "Save"} onSubmit={saveProjectName} />
  </div>;
}

export function HttpRequestPage() {
  return <ProjectLayout>{(projectId) => <ProjectRequestWorkspace key={projectId} projectId={projectId} />}</ProjectLayout>;
}

function ProjectRequestWorkspace({ projectId }: { projectId: string }) {
  const { locale } = usePreferences();
  const navigate = useNavigate();
  const scopedKey = (key: string) => projectLocalKey(projectId, key);
  const text: Labels = labels[locale];
  const environmentLabel = locale === "zh-CN" ? "环境" : locale === "zh-TW" ? "環境" : "Environment";
  const requestNameLabel = locale === "zh-CN" ? "请求名称" : locale === "zh-TW" ? "請求名稱" : "Request name";
  const requestNameRequired = locale === "zh-CN" ? "请输入请求名称" : locale === "zh-TW" ? "請輸入請求名稱" : "Enter a request name";
  const missingVariableLabel = locale === "zh-CN" ? "当前环境未设置此变量" : locale === "zh-TW" ? "目前環境未設定此變數" : "Not set in the current environment";
  const renameCollectionLabel = locale === "zh-CN" ? "重命名集合" : locale === "zh-TW" ? "重新命名集合" : "Rename collection";
  const stopLabel = locale === "zh-CN" ? "停止" : locale === "zh-TW" ? "停止" : "Stop";
  const deleteRequestConfirmation = locale === "zh-CN" ? "确定删除这个已保存的请求吗？" : locale === "zh-TW" ? "確定要刪除此已儲存的請求嗎？" : "Delete this saved request?";
  const [collections, setCollections] = useState<Collection[]>(() => localData<Collection[]>(scopedKey("collections"), []));
  const [environments] = useState<Environment[]>(() => loadEnvironments(projectId));
  const [activeEnvironmentId, setActiveEnvironmentId] = useState(() => localData(scopedKey("active-environment"), ""));
  const [history, setHistory] = useState<HistoryEntry[]>(() => localData<HistoryEntry[]>(scopedKey("history"), []));
  const [tabs, setTabs] = useState<RequestTab[]>(() => { const saved = uniqueRequestTabs(localData<RequestTab[]>(scopedKey("tabs"), [])); return saved.length ? saved : [{ id: makeId(), request: newDraft(text.newRequest), response: null }]; });
  const [binaryFiles, setBinaryFiles] = useState<Record<string, File>>({});
  const [navigationWidth, setNavigationWidth] = useState(272);
  const [requestPaneWidth, setRequestPaneWidth] = useState(900);
  const layoutRef = useRef<HTMLDivElement>(null);
  const workbenchRef = useRef<HTMLDivElement>(null);
  const requestControllerRef = useRef<AbortController | null>(null);
  const [activeTabId, setActiveTabId] = useState(() => localData(scopedKey("active-tab"), ""));
  const [section, setSection] = useState<"params" | "headers" | "auth" | "body">("params");
  const [responseSection, setResponseSection] = useState<"body" | "headers">("body");
  const [responseMode, setResponseMode] = useState<"pretty" | "raw">("pretty");
  const [sidebarMode, setSidebarMode] = useState<"collections" | "history">("collections");
  const [mobileSidebarOpen, setMobileSidebarOpen] = useState(false);
  const [busy, setBusy] = useState(false);
  const [filter, setFilter] = useState("");
  const [selectedCollectionId, setSelectedCollectionId] = useState("");
  const [namePrompt, setNamePrompt] = useState<{ mode: "collection" | "rename-collection"; initialValue: string; collectionId?: string } | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<Collection | null>(null);
  const [deleteRequestTarget, setDeleteRequestTarget] = useState<{ collectionId: string; requestId: string } | null>(null);

  const activeTab = tabs.find((tab) => tab.id === activeTabId) ?? tabs[0];
  const draft = activeTab?.request ?? newDraft();
  const response = activeTab?.response ?? null;
  const activeEnvironment = environments.find((environment) => environment.id === activeEnvironmentId) ?? environments[0];
  const variables = useMemo(() => Object.fromEntries((activeEnvironment?.variables ?? []).filter((variable) => variable.enabled && variable.key).map((variable) => [variable.key, variable.value])), [activeEnvironment]);

  useEffect(() => { saveLocal(scopedKey("tabs"), tabs); saveLocal(scopedKey("active-tab"), activeTabId); }, [tabs, activeTabId, projectId]);

  function persistCollections(next: Collection[]) { setCollections(next); saveLocal(scopedKey("collections"), next); }
  function persistHistory(next: HistoryEntry[]) { setHistory(next); saveLocal(scopedKey("history"), next); }
  function updateDraft(update: Partial<Draft>) {
    if (!activeTab) return;
    setTabs((current) => current.map((tab) => tab.id === activeTab.id ? { ...tab, request: { ...tab.request, ...update } } : tab));
  }
  function selectBinaryFile(file?: File) {
    if (!activeTab) return;
    if (file) setBinaryFiles((current) => ({ ...current, [activeTab.id]: file }));
    updateDraft({ bodyFileName: file?.name ?? "" });
  }
  function syncUrlQuery() {
    const split = splitUrlQuery(draft.url, draft.params);
    if (split.url === draft.url) return;
    const extras = draft.params.filter((item) => !split.params.some((urlParam) => urlParam.key === item.key && urlParam.value === item.value));
    updateDraft({ url: split.url, params: [...split.params, ...extras] });
  }
  function addTab(request = newDraft(text.newRequest), responseData: ResponseData | null = null, savedRef?: RequestTab["savedRef"], sourceHistoryId?: string) {
    const existing = savedRef
      ? tabs.find((tab) => tab.savedRef?.collectionId === savedRef.collectionId && tab.savedRef.requestId === savedRef.requestId)
      : sourceHistoryId ? tabs.find((tab) => tab.sourceHistoryId === sourceHistoryId) : undefined;
    if (existing) { setActiveTabId(existing.id); setSection("params"); return; }
    const id = makeId();
    setTabs((current) => [...current, { id, request, response: responseData, savedRef, sourceHistoryId }]);
    setActiveTabId(id);
    setSection("params");
  }
  function closeTab(id: string) {
    setBinaryFiles((current) => { const next = { ...current }; delete next[id]; return next; });
    setTabs((current) => {
      const remaining = current.filter((tab) => tab.id !== id);
      if (!remaining.length) {
        const fresh = { id: makeId(), request: newDraft(text.newRequest), response: null };
        setActiveTabId(fresh.id);
        return [fresh];
      }
      if (id === activeTabId) setActiveTabId(remaining[remaining.length - 1].id);
      return remaining;
    });
  }
  function createCollection() {
    setNamePrompt({ mode: "collection", initialValue: "" });
  }
  function renameCollection(collection: Collection) { setNamePrompt({ mode: "rename-collection", initialValue: collection.name, collectionId: collection.id }); }
  function saveRequest() {
    const name = draft.name.trim();
    if (!name) { toast.error(requestNameRequired); return; }
    const savedCollection = collections.find((collection) => collection.id === activeTab?.savedRef?.collectionId);
    const collection = savedCollection ?? collections.find((item) => item.id === selectedCollectionId) ?? collections[0] ?? {
      id: makeId(),
      name: locale === "zh-CN" ? "请求" : locale === "zh-TW" ? "請求" : "Requests",
      requests: [],
    };
    const existing = collection.requests.find((request) => request.id === activeTab?.savedRef?.requestId);
    const requestId = existing?.id ?? makeId();
    const saved: SavedRequest = { ...draft, id: requestId, name, savedAt: new Date().toISOString() };
    const nextCollections = collections.some((item) => item.id === collection.id)
      ? collections.map((item) => item.id === collection.id ? { ...item, requests: existing ? item.requests.map((request) => request.id === requestId ? saved : request) : [...item.requests, saved] } : item)
      : [...collections, { ...collection, requests: [...collection.requests, saved] }];
    persistCollections(nextCollections);
    if (activeTab) setTabs((current) => current.map((tab) => tab.id === activeTab.id ? { ...tab, request: { ...tab.request, name }, savedRef: { collectionId: collection.id, requestId } } : tab));
    setSelectedCollectionId(collection.id);
    toast.success(text.saved);
  }
  function deleteCollection(collection: Collection) {
    setDeleteTarget(collection);
  }
  function submitName(value: string) {
    if (!namePrompt || !value.trim()) return;
    if (namePrompt.mode === "collection") {
      const collection = { id: makeId(), name: value.trim(), requests: [] };
      persistCollections([...collections, collection]); setSelectedCollectionId(collection.id); toast.success(text.created);
    } else if (namePrompt.mode === "rename-collection") {
      persistCollections(collections.map((collection) => collection.id === namePrompt.collectionId ? { ...collection, name: value.trim() } : collection));
    }
    setNamePrompt(null);
  }
  function confirmDeleteCollection() {
    if (!deleteTarget) return;
    persistCollections(collections.filter((item) => item.id !== deleteTarget.id));
    if (selectedCollectionId === deleteTarget.id) setSelectedCollectionId("");
    setDeleteTarget(null); toast.success(text.deleted);
  }
  function confirmDeleteRequest() {
    if (!deleteRequestTarget) return;
    persistCollections(collections.map((collection) => collection.id === deleteRequestTarget.collectionId ? { ...collection, requests: collection.requests.filter((request) => request.id !== deleteRequestTarget.requestId) } : collection));
    setTabs((current) => current.map((tab) => tab.savedRef?.requestId === deleteRequestTarget.requestId ? { ...tab, savedRef: undefined } : tab));
    setDeleteRequestTarget(null);
  }
  function exportCollection(collection: Collection) {
    const blob = new Blob([JSON.stringify({ info: { name: collection.name, schema: "https://schema.getpostman.com/json/collection/v2.1.0/collection.json" }, item: toPostmanTree(collection.requests) }, null, 2)], { type: "application/json" });
    const link = document.createElement("a"); link.href = URL.createObjectURL(blob); link.download = `${collection.name.replace(/[^\w-]+/g, "-")}.postman_collection.json`; link.click(); URL.revokeObjectURL(link.href);
  }
  function importCollection(file?: File) {
    if (!file) return;
    void file.text().then((raw) => {
      const data = JSON.parse(raw) as { info?: { name?: string }; item?: ImportedItem[] };
      if (!Array.isArray(data.item)) throw new Error(text.loadFailed);
      const imported: Collection = { id: makeId(), name: data.info?.name || file.name.replace(/\.json$/i, ""), requests: flattenImported(data.item).map(({ name, folderPath, request }) => {
        const draft = newDraft();
        const importedUrl = typeof request.url === "string" ? undefined : request.url;
        draft.name = name; draft.method = request.method || "GET"; draft.url = typeof request.url === "string" ? request.url : importedUrl?.raw || "";
        if (importedUrl?.query?.length) { const [beforeHash, hash = ""] = draft.url.split("#", 2); draft.url = `${beforeHash.split("?", 1)[0]}${hash ? `#${hash}` : ""}`; }
        draft.body = request.body?.raw || ""; draft.bodyFileName = request.body?.file?.src?.split(/[\\/]/).pop() || ""; draft.bodyMode = request.body?.mode === "file" ? "binary" : request.body?.mode === "formdata" ? "form-data" : request.body?.mode === "urlencoded" ? "form-urlencoded" : draft.body ? (request.body?.options?.raw?.language === "json" || request.header?.some((header) => header.key?.toLowerCase() === "content-type" && header.value?.toLowerCase().includes("json")) ? "json" : request.body?.options?.raw?.language === "xml" ? "xml" : "text") : "none";
        const importedFields = request.body?.mode === "formdata" ? (request.body.formdata || []).filter((param) => param.type !== "file") : request.body?.urlencoded || [];
        draft.formParams = importedFields.map((param) => ({ ...emptyPair(), key: param.key || "", value: param.value || "", description: param.description || "", enabled: !param.disabled }));
        draft.params = (importedUrl?.query || []).map((param) => ({ ...emptyPair(), key: param.key || "", value: param.value || "", description: param.description || "", enabled: !param.disabled }));
        draft.headers = (request.header || []).map((header) => ({ ...emptyPair(), key: header.key || "", value: header.value || "", description: header.description || "", enabled: !header.disabled }));
        if (request.auth?.type === "bearer") { draft.auth = "bearer"; draft.authValue = request.auth.bearer?.find((item) => item.key === "token")?.value || ""; }
        if (request.auth?.type === "basic") { draft.auth = "basic"; draft.authValue = request.auth.basic?.find((item) => item.key === "username")?.value || ""; draft.authPassword = request.auth.basic?.find((item) => item.key === "password")?.value || ""; }
        if (request.auth?.type === "apikey") { draft.auth = "api-key"; draft.apiKeyName = request.auth.apikey?.find((item) => item.key === "key")?.value || ""; draft.apiKeyValue = request.auth.apikey?.find((item) => item.key === "value")?.value || ""; draft.apiKeyLocation = request.auth.apikey?.find((item) => item.key === "in")?.value === "query" ? "query" : "header"; }
        return { ...draft, id: makeId(), savedAt: new Date().toISOString(), folderPath: folderPath || undefined };
      }) };
      persistCollections([...collections, imported]); setSelectedCollectionId(imported.id); toast.success(text.collectionImported);
    }).catch(() => toast.error(text.loadFailed));
  }
  async function sendRequest() {
    if (!draft.url.trim()) { toast.error(text.urlInvalid); return; }
    const requestFile = activeTab ? binaryFiles[activeTab.id] : undefined;
    if (draft.bodyMode === "binary" && !requestFile) { toast.error(text.fileRequired); return; }
    if (requestFile && requestFile.size > 10 * 1024 * 1024) { toast.error("Request body is larger than 10 MB"); return; }
    const split = splitUrlQuery(interpolate(draft.url.trim(), variables), draft.params);
    const params = split.url === interpolate(draft.url.trim(), variables) ? split.params : [...split.params, ...draft.params.filter((item) => !split.params.some((urlParam) => urlParam.key === item.key && urlParam.value === item.value))];
    let url: URL;
    try { url = new URL(split.url); }
    catch { toast.error(text.urlInvalid); return; }
    params.filter((param) => param.enabled && param.key).forEach((param) => url.searchParams.append(interpolate(param.key, variables), interpolate(param.value, variables)));
    const headers: Record<string, string> = Object.fromEntries(draft.headers.filter((header) => header.enabled && header.key).map((header) => [interpolate(header.key, variables), interpolate(header.value, variables)]));
    const authValue = interpolate(draft.authValue, variables);
    if (draft.auth === "bearer" && authValue) headers.Authorization = `Bearer ${authValue}`;
    if (draft.auth === "basic") headers.Authorization = `Basic ${btoa(unescape(encodeURIComponent(`${interpolate(draft.authValue, variables)}:${interpolate(draft.authPassword, variables)}`)))}`;
    if (draft.auth === "api-key" && draft.apiKeyName) {
      if (draft.apiKeyLocation === "header") headers[interpolate(draft.apiKeyName, variables)] = interpolate(draft.apiKeyValue, variables);
      else url.searchParams.set(interpolate(draft.apiKeyName, variables), interpolate(draft.apiKeyValue, variables));
    }
    let requestBody = "";
    if (draft.bodyMode === "json" && draft.body) {
      requestBody = interpolate(draft.body, variables);
      if (!Object.keys(headers).some((key) => key.toLowerCase() === "content-type")) headers["Content-Type"] = "application/json";
    } else if (draft.bodyMode === "xml") {
      requestBody = interpolate(draft.body, variables);
      if (!Object.keys(headers).some((key) => key.toLowerCase() === "content-type")) headers["Content-Type"] = "application/xml; charset=utf-8";
    } else if (draft.bodyMode === "text") requestBody = interpolate(draft.body, variables);
    else if (draft.bodyMode === "form-urlencoded") {
      const form = new URLSearchParams();
      draft.formParams.filter((param) => param.enabled && param.key).forEach((param) => form.append(interpolate(param.key, variables), interpolate(param.value, variables)));
      requestBody = form.toString();
      if (!Object.keys(headers).some((key) => key.toLowerCase() === "content-type")) headers["Content-Type"] = "application/x-www-form-urlencoded";
    }
    const requestDraft = { ...draft, url: split.url, params };
    setBusy(true);
    const controller = new AbortController();
    requestControllerRef.current = controller;
    try {
      const formData = draft.formParams.filter((param) => param.enabled && param.key).map((param) => ({ key: interpolate(param.key, variables), value: interpolate(param.value, variables) }));
      const bodyBase64 = draft.bodyMode === "binary" && requestFile ? arrayBufferToBase64(await requestFile.arrayBuffer()) : "";
      const result = await api<ResponseData>("/api/http/execute", { method: "POST", signal: controller.signal, body: JSON.stringify({ method: draft.method.toUpperCase(), url: url.toString(), headers, body: requestBody, bodyMode: draft.bodyMode, bodyBase64, bodyContentType: requestFile?.type || "application/octet-stream", formData }) });
      const entry: HistoryEntry = { id: makeId(), request: requestDraft, response: result, createdAt: new Date().toISOString() };
      persistHistory([entry, ...history].slice(0, 100));
      setTabs((current) => current.map((tab) => tab.id === activeTab?.id ? { ...tab, response: result } : tab));
    } catch (error) { if (!(error instanceof DOMException && error.name === "AbortError")) toast.error(error instanceof Error ? error.message : text.requestFailed); }
    finally { requestControllerRef.current = null; setBusy(false); }
  }
  function openSaved(request: SavedRequest) { const collectionId = collections.find((collection) => collection.requests.some((item) => item.id === request.id))?.id ?? ""; addTab({ ...request }, null, { collectionId, requestId: request.id }); setSelectedCollectionId(collectionId); setMobileSidebarOpen(false); }
  function openHistory(entry: HistoryEntry) { addTab(entry.request, entry.response, undefined, entry.id); setMobileSidebarOpen(false); }
  function resizeNavigation(clientX: number) {
    const bounds = layoutRef.current?.getBoundingClientRect();
    if (!bounds) return;
    const max = Math.max(200, Math.min(480, bounds.width - 680));
    setNavigationWidth(Math.max(200, Math.min(max, clientX - bounds.left)));
  }
  function resizeRequestPane(clientX: number) {
    const bounds = workbenchRef.current?.getBoundingClientRect();
    if (!bounds) return;
    const max = Math.max(440, Math.min(1400, bounds.width - 400));
    setRequestPaneWidth(Math.max(440, Math.min(max, clientX - bounds.left)));
  }
  function onResizeNavigationKey(event: KeyboardEvent<HTMLDivElement>) {
    if (event.key !== "ArrowLeft" && event.key !== "ArrowRight") return;
    event.preventDefault();
    resizeNavigation((layoutRef.current?.getBoundingClientRect().left ?? 0) + navigationWidth + (event.key === "ArrowRight" ? 16 : -16));
  }
  function onResizeRequestKey(event: KeyboardEvent<HTMLDivElement>) {
    if (event.key !== "ArrowLeft" && event.key !== "ArrowRight") return;
    event.preventDefault();
    resizeRequestPane((workbenchRef.current?.getBoundingClientRect().left ?? 0) + requestPaneWidth + (event.key === "ArrowRight" ? 16 : -16));
  }
  async function copyResponse() { if (!response) return; try { await navigator.clipboard.writeText(response.body); toast.success(text.copy); } catch { toast.error(text.copy); } }
  async function copyCurl() {
    const quote = (value: string) => `'${value.replace(/'/g, "'\\''")}'`;
    const rawUrl = interpolate(draft.url.trim(), variables);
    const split = splitUrlQuery(rawUrl, draft.params);
    const params = split.url === rawUrl ? split.params : [...split.params, ...draft.params.filter((item) => !split.params.some((urlParam) => urlParam.key === item.key && urlParam.value === item.value))];
    let url = split.url;
    try {
      const parsed = new URL(url);
      params.filter((param) => param.enabled && param.key).forEach((param) => parsed.searchParams.append(interpolate(param.key, variables), interpolate(param.value, variables)));
      if (draft.auth === "api-key" && draft.apiKeyLocation === "query" && draft.apiKeyName) parsed.searchParams.set(interpolate(draft.apiKeyName, variables), interpolate(draft.apiKeyValue, variables));
      url = parsed.toString();
    } catch { toast.error(text.urlInvalid); return; }
    const headers = draft.headers.filter((header) => header.enabled && header.key).map((header) => `-H ${quote(`${interpolate(header.key, variables)}: ${interpolate(header.value, variables)}`)}`);
    if (draft.auth === "bearer" && draft.authValue) headers.push(`-H ${quote(`Authorization: Bearer ${interpolate(draft.authValue, variables)}`)}`);
    if (draft.auth === "basic") headers.push(`-H ${quote(`Authorization: Basic ${btoa(unescape(encodeURIComponent(`${interpolate(draft.authValue, variables)}:${interpolate(draft.authPassword, variables)}`)))}`)}`);
    if (draft.auth === "api-key" && draft.apiKeyLocation === "header" && draft.apiKeyName) headers.push(`-H ${quote(`${interpolate(draft.apiKeyName, variables)}: ${interpolate(draft.apiKeyValue, variables)}`)}`);
    const hasContentType = draft.headers.some((item) => item.enabled && item.key.toLowerCase() === "content-type");
    if (draft.bodyMode === "json" && draft.body && !hasContentType) headers.push(`-H ${quote("Content-Type: application/json")}`);
    if (draft.bodyMode === "xml" && !hasContentType) headers.push(`-H ${quote("Content-Type: application/xml; charset=utf-8")}`);
    if (draft.bodyMode === "form-urlencoded" && !hasContentType) headers.push(`-H ${quote("Content-Type: application/x-www-form-urlencoded")}`);
    if (draft.bodyMode === "binary" && !hasContentType) headers.push(`-H ${quote(`Content-Type: ${activeTab ? binaryFiles[activeTab.id]?.type || "application/octet-stream" : "application/octet-stream"}`)}`);
    if (draft.bodyMode === "form-data") {
      for (let index = headers.length - 1; index >= 0; index--) if (/content-type/i.test(headers[index])) headers.splice(index, 1);
    }
    const body = draft.bodyMode === "none" ? "" : draft.bodyMode === "binary" ? ` --data-binary @${quote(draft.bodyFileName)}` : draft.bodyMode === "form-urlencoded" ? ` --data ${quote(new URLSearchParams(draft.formParams.filter((param) => param.enabled && param.key).map((param) => [interpolate(param.key, variables), interpolate(param.value, variables)])).toString())}` : draft.bodyMode === "form-data" ? draft.formParams.filter((param) => param.enabled && param.key).map((param) => ` --form-string ${quote(`${interpolate(param.key, variables)}=${interpolate(param.value, variables)}`)}`).join("") : ` --data-raw ${quote(interpolate(draft.body, variables))}`;
    try { await navigator.clipboard.writeText(`curl -X ${draft.method.toUpperCase()} ${quote(url)} ${headers.join(" ")}${body}`.trim()); toast.success(text.copyCurl); }
    catch { toast.error(text.copyCurl); }
  }

  return <div ref={layoutRef} className="relative flex min-h-0 flex-1 overflow-hidden bg-background">
    {mobileSidebarOpen && <button type="button" aria-label={text.close} className="absolute inset-0 z-10 bg-black/30 md:hidden" onClick={() => setMobileSidebarOpen(false)} />}
    <aside className={`absolute inset-y-0 left-0 z-20 shrink-0 flex-col rounded-lg border bg-card md:static md:flex ${mobileSidebarOpen ? "flex" : "hidden"}`} style={{ width: navigationWidth }}>
        <div className="flex h-12 items-center justify-between border-b px-3"><div className="flex gap-1"><Button size="sm" variant={sidebarMode === "collections" ? "secondary" : "ghost"} onClick={() => setSidebarMode("collections")}><Braces />{text.collections}</Button><Button size="sm" variant={sidebarMode === "history" ? "secondary" : "ghost"} onClick={() => setSidebarMode("history")}><History />{text.history}</Button></div>{sidebarMode === "collections" ? <Button size="icon-xs" variant="ghost" aria-label={text.newCollection} title={text.newCollection} onClick={createCollection}><FolderPlus /></Button> : <Button size="icon-xs" variant="ghost" aria-label={text.remove} title={text.remove} onClick={() => { persistHistory([]); }} disabled={!history.length}><Trash2 /></Button>}</div>
      {sidebarMode === "collections" ? <div className="min-h-0 flex-1 overflow-y-auto p-2">
        <Input className="mb-2 h-8" placeholder={text.search} value={filter} onChange={(event) => setFilter(event.target.value)} />
        {collections.filter((collection) => collection.name.toLowerCase().includes(filter.toLowerCase())).map((collection) => <section key={collection.id} className="mb-2">
          <div className={`group flex items-center gap-1 rounded-md px-2 py-1.5 hover:bg-accent ${selectedCollectionId === collection.id ? "bg-accent/70" : ""}`}><button type="button" className="min-w-0 flex-1 truncate text-left text-xs font-semibold" onClick={() => setSelectedCollectionId(collection.id)}>{collection.name}<span className="ml-1 text-muted-foreground">{collection.requests.length}</span></button><Button size="icon-xs" variant="ghost" className="opacity-0 group-hover:opacity-100" aria-label={renameCollectionLabel} title={renameCollectionLabel} onClick={() => renameCollection(collection)}><Pencil /></Button><Button size="icon-xs" variant="ghost" className="opacity-0 group-hover:opacity-100" aria-label={text.export} title={text.export} onClick={() => exportCollection(collection)}><Download /></Button><Button size="icon-xs" variant="ghost" className="opacity-0 group-hover:opacity-100" aria-label={text.deleteCollection} title={text.deleteCollection} onClick={() => deleteCollection(collection)}><Trash2 /></Button></div>
          {collection.requests.filter((request) => !request.folderPath).map((request) => <SavedRequestRow key={request.id} request={request} onOpen={() => openSaved(request)} onDelete={() => setDeleteRequestTarget({ collectionId: collection.id, requestId: request.id })} deleteLabel={text.remove} />)}
          {[...new Set(collection.requests.map((request) => request.folderPath).filter((path): path is string => Boolean(path)))].map((folderPath) => <details key={folderPath} className="mt-1 pl-2"><summary className="cursor-pointer rounded-md px-2 py-1.5 text-xs text-muted-foreground hover:bg-accent">{folderPath}</summary>{collection.requests.filter((request) => request.folderPath === folderPath).map((request) => <SavedRequestRow key={request.id} request={request} onOpen={() => openSaved(request)} onDelete={() => setDeleteRequestTarget({ collectionId: collection.id, requestId: request.id })} deleteLabel={text.remove} />)}</details>)}
        </section>)}
        {!collections.length && <p className="px-2 py-4 text-xs text-muted-foreground">{text.emptyCollections}</p>}
        <label className="mt-2 flex cursor-pointer items-center gap-2 rounded-md px-2 py-2 text-xs text-muted-foreground hover:bg-accent"><FilePlus2 className="size-4" />{text.import}<input className="hidden" type="file" accept="application/json,.json" onChange={(event) => { importCollection(event.target.files?.[0]); event.currentTarget.value = ""; }} /></label>
      </div> : <div className="min-h-0 flex-1 overflow-y-auto p-2">{history.map((entry) => <button key={entry.id} type="button" className="mb-1 flex w-full items-start gap-2 rounded-md px-2 py-2 text-left hover:bg-accent" onClick={() => openHistory(entry)}><span className="mt-0.5 w-12 shrink-0 font-mono text-[10px] font-bold text-emerald-600">{entry.request.method}</span><span className="min-w-0 flex-1"><span className="block truncate text-xs">{entry.request.url}</span><span className="mt-1 block text-[10px] text-muted-foreground">{entry.response.status} · {new Date(entry.createdAt).toLocaleString(locale)}</span></span></button>)}{!history.length && <p className="px-2 py-4 text-xs text-muted-foreground">{text.emptyHistory}</p>}</div>}
    </aside>

    <div role="separator" aria-orientation="vertical" aria-label={text.collections} aria-valuemin={200} aria-valuemax={480} aria-valuenow={navigationWidth} tabIndex={0} className="group hidden w-3 shrink-0 cursor-col-resize touch-none items-center justify-center outline-none md:flex" onPointerDown={(event: PointerEvent<HTMLDivElement>) => { event.preventDefault(); event.currentTarget.setPointerCapture(event.pointerId); }} onPointerMove={(event: PointerEvent<HTMLDivElement>) => { if (event.buttons === 1) resizeNavigation(event.clientX); }} onKeyDown={onResizeNavigationKey}><span className="h-10 w-1 rounded-full bg-border transition-colors group-hover:bg-primary group-focus-visible:bg-primary" /></div>

    <main className="flex min-w-0 flex-1 flex-col overflow-hidden">
      <div className="flex h-11 shrink-0 items-center border-b bg-muted/20 px-2">
        <Button size="icon-xs" variant="ghost" className="mr-1 md:hidden" aria-label={text.collections} title={text.collections} onClick={() => setMobileSidebarOpen(true)}><PanelLeft /></Button>
        <div className="flex min-w-0 flex-1 items-center gap-1 overflow-x-auto">{tabs.map((tab) => <div key={tab.id} className={`group flex h-8 max-w-56 shrink-0 items-center gap-2 rounded-t-md border px-3 text-xs ${tab.id === activeTab?.id ? "border-b-background bg-background" : "border-transparent text-muted-foreground"}`}><button type="button" className="truncate" onClick={() => setActiveTabId(tab.id)}>{tab.request.name || text.requestTab}</button><button type="button" aria-label={text.close} onClick={() => closeTab(tab.id)} className="opacity-60 hover:opacity-100"><X className="size-3" /></button></div>)}<Button size="icon-xs" variant="ghost" className="sticky right-0 shrink-0 bg-background" aria-label={text.newRequest} title={text.newRequest} onClick={() => addTab()}><Plus /></Button></div>
        <div className="ml-1 flex items-center gap-1"><Select value={activeEnvironment?.id ?? ""} onValueChange={(value) => { if (value) { setActiveEnvironmentId(value); saveLocal(scopedKey("active-environment"), value); } }}><SelectTrigger aria-label={environmentLabel} className="h-8 w-44"><SelectValue>{activeEnvironment?.name ?? environmentLabel}</SelectValue></SelectTrigger><SelectContent align="end">{environments.map((environment) => <SelectItem key={environment.id} value={environment.id}>{environment.name}</SelectItem>)}</SelectContent></Select><Button size="icon" variant="ghost" aria-label={locale === "zh-CN" ? "环境设置" : locale === "zh-TW" ? "環境設定" : "Environment settings"} title={locale === "zh-CN" ? "环境设置" : locale === "zh-TW" ? "環境設定" : "Environment settings"} onClick={() => navigate("/http/environments")}><Settings2 /></Button></div>
      </div>
      <div ref={workbenchRef} className="grid min-h-0 flex-1 grid-cols-1 grid-rows-[minmax(16rem,1fr)_minmax(12rem,0.8fr)] overflow-y-auto xl:grid-cols-[minmax(440px,min(var(--request-pane-width),calc(100%_-_400px)))_12px_minmax(360px,1fr)] xl:grid-rows-1 xl:overflow-hidden" style={{ "--request-pane-width": `${requestPaneWidth}px` } as CSSProperties}>
        <section className="min-h-0 min-w-0 overflow-y-auto border-b p-4 md:p-6 xl:border-r xl:border-b-0">
        <div className="border-b pb-4 md:pb-6">
          <div className="mb-3 flex items-center gap-2"><label htmlFor="request-name" className="shrink-0 text-xs font-medium text-muted-foreground">{requestNameLabel}</label><Input id="request-name" className="h-9 min-w-0 max-w-md font-medium" value={draft.name} onChange={(event) => updateDraft({ name: event.target.value })} /></div>
          <div className="flex flex-col gap-2 sm:flex-row">{!methods.includes(draft.method) && <Input className="h-10 w-full shrink-0 font-mono sm:w-36" aria-label={text.customMethod} placeholder={text.customMethod} value={draft.method} onChange={(event) => updateDraft({ method: event.target.value })} />}<Select value={methods.includes(draft.method) ? draft.method : "CUSTOM"} onValueChange={(value) => { if (value === "CUSTOM") updateDraft({ method: "" }); else if (value) updateDraft({ method: value }); }}><SelectTrigger aria-label={text.method} className="h-10 w-full shrink-0 font-mono sm:w-36"><SelectValue /></SelectTrigger><SelectContent>{methods.map((method) => <SelectItem key={method} value={method}>{method}</SelectItem>)}<SelectItem value="CUSTOM">{text.customMethod}</SelectItem></SelectContent></Select><VariableInput className="h-10 min-w-0 flex-1 font-mono" variables={variables} missingVariableLabel={missingVariableLabel} placeholder={text.url} value={draft.url} onChange={(event) => updateDraft({ url: event.target.value })} onBlur={syncUrlQuery} onKeyDown={(event) => { if (event.key === "Enter") { syncUrlQuery(); void sendRequest(); } }} /><Button className="h-10" onClick={() => busy ? requestControllerRef.current?.abort() : void sendRequest()} disabled={!busy && !draft.url.trim()}><Send />{busy ? stopLabel : text.send}</Button><Button variant="outline" className="h-10" onClick={saveRequest}><Save />{text.save}</Button><Button size="icon" variant="ghost" className="h-10 w-10 shrink-0" aria-label={text.copyCurl} title={text.copyCurl} onClick={() => void copyCurl()}><Copy /></Button></div>
          <div className="mt-4 flex gap-1 overflow-x-auto border-b">{([{ id: "params", label: text.params }, { id: "headers", label: text.headers }, { id: "auth", label: text.auth }, { id: "body", label: text.body }] as const).map((item) => <button key={item.id} type="button" onClick={() => setSection(item.id)} className={`border-b-2 px-3 py-2 text-xs ${section === item.id ? "border-primary font-medium text-foreground" : "border-transparent text-muted-foreground hover:text-foreground"}`}>{item.label}{item.id === "params" && draft.params.filter((pair) => pair.enabled && pair.key).length ? ` (${draft.params.filter((pair) => pair.enabled && pair.key).length})` : ""}{item.id === "headers" && draft.headers.filter((pair) => pair.enabled && pair.key).length ? ` (${draft.headers.filter((pair) => pair.enabled && pair.key).length})` : ""}</button>)}</div>
          <div className="min-h-44 pt-3">
            {section === "params" && <PairEditor rows={draft.params} label={text.query} addLabel={text.addParam} text={text} variables={variables} missingVariableLabel={missingVariableLabel} onChange={(rows) => updateDraft({ params: rows })} />}
            {section === "headers" && <PairEditor rows={draft.headers} label={text.headers} addLabel={text.addHeader} text={text} variables={variables} missingVariableLabel={missingVariableLabel} keySuggestions={commonHeaders} valueSuggestionsByKey={commonHeaderValues} onChange={(rows) => updateDraft({ headers: rows })} />}
            {section === "auth" && <div className="max-w-2xl space-y-3"><label className="block text-xs font-medium">{text.auth}</label><Select value={draft.auth} onValueChange={(value) => value && updateDraft({ auth: value as AuthType })}><SelectTrigger className="w-56"><SelectValue /></SelectTrigger><SelectContent><SelectItem value="none">{text.none}</SelectItem><SelectItem value="bearer">{text.bearer}</SelectItem><SelectItem value="basic">{text.basic}</SelectItem><SelectItem value="api-key">{text.apiKey}</SelectItem></SelectContent></Select>{draft.auth === "bearer" && <VariableInput type="password" className="min-w-0" variables={variables} missingVariableLabel={missingVariableLabel} placeholder={text.token} value={draft.authValue} onChange={(event) => updateDraft({ authValue: event.target.value })} />}{draft.auth === "basic" && <div className="grid gap-2 sm:grid-cols-2"><VariableInput className="min-w-0" variables={variables} missingVariableLabel={missingVariableLabel} placeholder={text.username} value={draft.authValue} onChange={(event) => updateDraft({ authValue: event.target.value })} /><VariableInput type="password" className="min-w-0" variables={variables} missingVariableLabel={missingVariableLabel} placeholder={text.password} value={draft.authPassword} onChange={(event) => updateDraft({ authPassword: event.target.value })} /></div>}{draft.auth === "api-key" && <div className="grid gap-2 sm:grid-cols-[1fr_1fr_auto]"><VariableInput className="min-w-0" variables={variables} missingVariableLabel={missingVariableLabel} placeholder={text.key} value={draft.apiKeyName} onChange={(event) => updateDraft({ apiKeyName: event.target.value })} /><VariableInput className="min-w-0" variables={variables} missingVariableLabel={missingVariableLabel} placeholder={text.value} value={draft.apiKeyValue} onChange={(event) => updateDraft({ apiKeyValue: event.target.value })} /><Select value={draft.apiKeyLocation} onValueChange={(value) => value && updateDraft({ apiKeyLocation: value as "header" | "query" })}><SelectTrigger><SelectValue /></SelectTrigger><SelectContent><SelectItem value="header">{text.headers}</SelectItem><SelectItem value="query">{text.params}</SelectItem></SelectContent></Select></div>}</div>}
            {section === "body" && <div className="space-y-2"><Select value={draft.bodyMode} onValueChange={(value) => value && updateDraft({ bodyMode: value as Draft["bodyMode"] })}><SelectTrigger className="w-56"><SelectValue /></SelectTrigger><SelectContent><SelectItem value="none">{text.none}</SelectItem><SelectItem value="json">{text.rawJson}</SelectItem><SelectItem value="xml">{text.rawXml}</SelectItem><SelectItem value="text">{text.rawText}</SelectItem><SelectItem value="form-urlencoded">x-www-form-urlencoded</SelectItem><SelectItem value="form-data">form-data</SelectItem><SelectItem value="binary">{text.binary}</SelectItem></SelectContent></Select>{draft.bodyMode === "none" ? <p className="py-8 text-center text-xs text-muted-foreground">{text.noBody}</p> : draft.bodyMode === "binary" ? <div className="flex flex-wrap items-center gap-3 rounded-md border p-4"><label className="inline-flex h-9 cursor-pointer items-center rounded-md border px-3 text-sm font-medium hover:bg-accent">{text.chooseFile}<input type="file" className="hidden" onChange={(event) => { selectBinaryFile(event.target.files?.[0]); event.currentTarget.value = ""; }} /></label><span className="break-all text-xs text-muted-foreground">{draft.bodyFileName || text.noFile}</span></div> : draft.bodyMode === "form-urlencoded" || draft.bodyMode === "form-data" ? <PairEditor rows={draft.formParams} label={draft.bodyMode === "form-data" ? "form-data" : "x-www-form-urlencoded"} addLabel={text.addParam} text={text} variables={variables} missingVariableLabel={missingVariableLabel} onChange={(rows) => updateDraft({ formParams: rows })} /> : <VariableTextarea className="min-h-48 font-mono text-xs" variables={variables} missingVariableLabel={missingVariableLabel} value={draft.body} onChange={(event) => updateDraft({ body: event.target.value })} placeholder={draft.bodyMode === "json" ? '{\n  "name": "example"\n}' : draft.bodyMode === "xml" ? "<root>\n  <name>example</name>\n</root>" : ""} />}</div>}
          </div>
        </div>

        </section>
        <div role="separator" aria-orientation="vertical" aria-label={text.response} aria-valuemin={440} aria-valuemax={1400} aria-valuenow={requestPaneWidth} tabIndex={0} className="group hidden cursor-col-resize touch-none items-center justify-center outline-none xl:flex" onPointerDown={(event: PointerEvent<HTMLDivElement>) => { event.preventDefault(); event.currentTarget.setPointerCapture(event.pointerId); }} onPointerMove={(event: PointerEvent<HTMLDivElement>) => { if (event.buttons === 1) resizeRequestPane(event.clientX); }} onKeyDown={onResizeRequestKey}><span className="h-10 w-1 rounded-full bg-border transition-colors group-hover:bg-primary group-focus-visible:bg-primary" /></div>
        <section className="flex min-h-0 min-w-0 flex-col overflow-hidden">
          <div className="flex min-h-12 shrink-0 flex-wrap items-center justify-between gap-2 border-b px-4 md:px-6"><div className="flex items-center gap-3"><h2 className="text-sm font-semibold">{text.response}</h2>{response && <div className="flex items-center gap-2"><Badge variant={response.status >= 400 ? "destructive" : "secondary"}>{response.status} {response.statusText}</Badge><span className="text-xs text-muted-foreground">{response.durationMs} ms</span><span className="text-xs text-muted-foreground">{formatBytes(response.size)}</span></div>}</div>{response && <div className="flex items-center gap-2"><Button size="sm" variant="ghost" onClick={() => void copyResponse()}><Copy />{text.copy}</Button><Button size="sm" variant="ghost" onClick={() => setResponseMode((mode) => mode === "pretty" ? "raw" : "pretty")}>{responseMode === "pretty" ? text.raw : text.pretty}</Button></div>}</div>
          {response ? <><div className="flex gap-1 border-b px-4 md:px-6">{([{ id: "body", label: text.responseBody }, { id: "headers", label: text.responseHeaders }] as const).map((item) => <button key={item.id} type="button" onClick={() => setResponseSection(item.id)} className={`border-b-2 px-3 py-2 text-xs ${responseSection === item.id ? "border-primary font-medium" : "border-transparent text-muted-foreground"}`}>{item.label}</button>)}</div><div className="min-h-0 flex-1 overflow-auto p-4 md:p-6">{responseSection === "body" ? response.body ? <pre className="whitespace-pre-wrap break-all font-mono text-xs leading-5">{responseMode === "pretty" ? prettyBody(response.body, response.headers["Content-Type"] || response.headers["content-type"] || "") : response.body}</pre> : <p className="text-xs text-muted-foreground">{text.responseEmpty}</p> : <pre className="whitespace-pre-wrap break-all font-mono text-xs leading-5">{JSON.stringify(response.headers, null, 2)}</pre>}{response.truncated && <p className="mt-4 text-xs text-amber-600">{text.truncated}</p>}{response.finalUrl && <p className="mt-4 break-all text-[10px] text-muted-foreground">{response.finalUrl}</p>}</div></> : <div className="flex min-h-64 flex-1 flex-col items-center justify-center gap-2 text-center text-muted-foreground"><Activity className="size-8 opacity-50" /><p className="text-xs">{text.noResponse}</p></div>}
        </section>
      </div>
    </main>
    <PromptDialog open={Boolean(namePrompt)} onOpenChange={(open) => { if (!open) setNamePrompt(null); }} title={namePrompt?.mode === "collection" ? text.createCollectionPrompt : renameCollectionLabel} initialValue={namePrompt?.initialValue ?? ""} submitLabel={namePrompt?.mode === "rename-collection" ? text.save : text.add} onSubmit={submitName} />
    <ConfirmDialog open={Boolean(deleteTarget)} onOpenChange={(open) => { if (!open) setDeleteTarget(null); }} title={text.deleteCollection} description={text.confirmDelete} confirmLabel={text.deleteCollection} destructive onConfirm={confirmDeleteCollection} />
    <ConfirmDialog open={Boolean(deleteRequestTarget)} onOpenChange={(open) => { if (!open) setDeleteRequestTarget(null); }} title={text.remove} description={deleteRequestConfirmation} confirmLabel={text.remove} destructive onConfirm={confirmDeleteRequest} />
  </div>;
}

export function EnvironmentSettingsPage() {
  return <ProjectLayout>{(projectId) => <EnvironmentSettingsWorkspace key={projectId} projectId={projectId} />}</ProjectLayout>;
}

function EnvironmentSettingsWorkspace({ projectId }: { projectId: string }) {
  const { locale } = usePreferences();
  const scopedKey = (key: string) => projectLocalKey(projectId, key);
  const title = locale === "zh-CN" ? "环境配置" : locale === "zh-TW" ? "環境設定" : "Environment settings";
  const variablesLabel = locale === "zh-CN" ? "环境变量" : locale === "zh-TW" ? "環境變數" : "Environment variables";
  const addLabel = locale === "zh-CN" ? "新建环境" : locale === "zh-TW" ? "新增環境" : "New environment";
  const importLabel = locale === "zh-CN" ? "导入环境" : locale === "zh-TW" ? "匯入環境" : "Import environment";
  const exportLabel = locale === "zh-CN" ? "导出环境" : locale === "zh-TW" ? "匯出環境" : "Export environment";
  const nameLabel = locale === "zh-CN" ? "环境名称" : locale === "zh-TW" ? "環境名稱" : "Environment name";
  const [environments, setEnvironments] = useState<Environment[]>(() => loadEnvironments(projectId));
  const [activeId, setActiveId] = useState(() => localData<string>(scopedKey("active-environment"), ""));
  const [namePromptOpen, setNamePromptOpen] = useState(false);
  const [deleteTarget, setDeleteTarget] = useState<Environment | null>(null);
  const active = environments.find((environment) => environment.id === activeId) ?? environments[0];

  function persist(next: Environment[]) { setEnvironments(next); saveLocal(scopedKey("environments"), next); }
  function updateActive(update: Partial<Environment>) {
    if (!active) return;
    persist(environments.map((environment) => environment.id === active.id ? { ...environment, ...update } : environment));
  }
  function addEnvironment(name: string) {
    if (!name.trim()) return;
    const environment: Environment = { id: makeId(), name: name.trim(), variables: [] };
    persist([...environments, environment]); setActiveId(environment.id); saveLocal(scopedKey("active-environment"), environment.id);
    setNamePromptOpen(false);
  }
  function confirmDelete() {
    if (!deleteTarget) return;
    let next = environments.filter((environment) => environment.id !== deleteTarget.id);
    if (!next.length) next = [{ id: makeId(), name: "Development", variables: [] }];
    persist(next);
    if (active?.id === deleteTarget.id) { setActiveId(next[0].id); saveLocal(scopedKey("active-environment"), next[0].id); }
    setDeleteTarget(null);
  }
  function exportActive() {
    if (!active) return;
    const data = { name: active.name, values: active.variables.map((variable) => ({ key: variable.key, value: variable.value, enabled: variable.enabled, type: "default" })), _postman_variable_scope: "environment", _postman_exported_at: new Date().toISOString(), _postman_exported_using: "Mock API Studio" };
    const href = URL.createObjectURL(new Blob([JSON.stringify(data, null, 2)], { type: "application/json" }));
    const anchor = document.createElement("a"); anchor.href = href; anchor.download = `${active.name.replace(/[^\w-]+/g, "-")}.postman_environment.json`; anchor.click(); URL.revokeObjectURL(href);
  }
  function importEnvironment(file?: File) {
    if (!file) return;
    void file.text().then((raw) => {
      const data = JSON.parse(raw) as { name?: string; values?: Array<{ key?: string; value?: string; enabled?: boolean; description?: string }> };
      if (!Array.isArray(data.values)) throw new Error("Invalid environment file");
      const environment: Environment = { id: makeId(), name: data.name || file.name.replace(/\.json$/i, ""), variables: data.values.map((item) => ({ ...emptyPair(), key: item.key || "", value: item.value || "", description: item.description || "", enabled: item.enabled !== false })) };
      const next = [...environments, environment]; persist(next); setActiveId(environment.id); saveLocal(scopedKey("active-environment"), environment.id);
    }).catch(() => toast.error(locale === "zh-CN" ? "无法读取环境文件" : locale === "zh-TW" ? "無法讀取環境檔案" : "Could not read environment file"));
  }

  return <div className="grid min-h-0 flex-1 grid-cols-1 grid-rows-[minmax(9rem,30%)_minmax(0,1fr)] gap-3 p-3 xl:grid-cols-[18rem_minmax(0,1fr)] xl:grid-rows-1">
    <aside className="flex min-h-0 flex-col overflow-hidden rounded-lg border bg-card">
      <div className="flex h-12 shrink-0 items-center justify-between border-b px-3"><h1 className="text-sm font-semibold">{title}</h1><Button size="icon" variant="ghost" aria-label={addLabel} title={addLabel} onClick={() => setNamePromptOpen(true)}><Plus /></Button></div>
      <nav aria-label={title} className="min-h-0 flex-1 space-y-1 overflow-y-auto p-2">{environments.map((environment) => <div key={environment.id} className={`group flex items-center rounded-md ${environment.id === active?.id ? "bg-accent text-accent-foreground" : "hover:bg-accent"}`}><button type="button" className="min-w-0 flex-1 truncate px-3 py-2 text-left text-sm" onClick={() => { setActiveId(environment.id); saveLocal(scopedKey("active-environment"), environment.id); }}>{environment.name}</button><Button size="icon-xs" variant="ghost" className="mr-1 opacity-0 group-hover:opacity-100" aria-label={locale === "zh-CN" ? "删除环境" : locale === "zh-TW" ? "刪除環境" : "Delete environment"} onClick={() => setDeleteTarget(environment)}><Trash2 /></Button></div>)}</nav>
      <div className="border-t p-2"><label className="flex cursor-pointer items-center gap-2 rounded-md px-2 py-2 text-xs text-muted-foreground hover:bg-accent"><FilePlus2 className="size-4" />{importLabel}<input type="file" accept="application/json,.json" className="hidden" onChange={(event) => { importEnvironment(event.target.files?.[0]); event.currentTarget.value = ""; }} /></label></div>
    </aside>
    <main className="min-h-0 min-w-0 overflow-y-auto rounded-lg border bg-card p-4 md:p-6">
      <div className="mx-auto w-full max-w-5xl"><Link to="/http" className="mb-4 inline-flex h-8 items-center gap-2 rounded-md px-2 text-xs text-muted-foreground hover:bg-accent hover:text-accent-foreground"><ArrowLeft className="size-4" />HTTP Request</Link>{active ? <div className="space-y-6"><div className="flex flex-wrap items-end justify-between gap-3 border-b pb-4"><label className="min-w-60 flex-1 space-y-2"><span className="text-xs font-medium text-muted-foreground">{nameLabel}</span><Input className="h-10 text-base font-semibold" value={active.name} onChange={(event) => updateActive({ name: event.target.value })} /></label><Button variant="outline" onClick={exportActive}><Download />{exportLabel}</Button></div><PairEditor rows={active.variables} label={variablesLabel} addLabel={locale === "zh-CN" ? "添加变量" : locale === "zh-TW" ? "新增變數" : "Add variable"} text={labels[locale]} onChange={(variables) => updateActive({ variables })} /></div> : <div className="flex h-full items-center justify-center text-sm text-muted-foreground">{title}</div>}</div>
    </main>
    <PromptDialog open={namePromptOpen} onOpenChange={setNamePromptOpen} title={addLabel} submitLabel={locale === "zh-CN" ? "创建" : locale === "zh-TW" ? "建立" : "Create"} onSubmit={addEnvironment} />
    <ConfirmDialog open={Boolean(deleteTarget)} onOpenChange={(open) => { if (!open) setDeleteTarget(null); }} title={locale === "zh-CN" ? "删除环境" : locale === "zh-TW" ? "刪除環境" : "Delete environment"} description={locale === "zh-CN" ? `确定删除“${deleteTarget?.name ?? ""}”环境吗？` : locale === "zh-TW" ? `確定刪除「${deleteTarget?.name ?? ""}」環境嗎？` : `Delete the â€œ${deleteTarget?.name ?? ""}â€ environment?`} confirmLabel={locale === "zh-CN" ? "删除" : locale === "zh-TW" ? "刪除" : "Delete"} destructive onConfirm={confirmDelete} />
  </div>;
}

function SavedRequestRow({ request, onOpen, onDelete, deleteLabel }: { request: SavedRequest; onOpen: () => void; onDelete: () => void; deleteLabel: string }) {
  return <div className="group/request flex items-center rounded-md hover:bg-accent"><button type="button" className="flex min-w-0 flex-1 items-center gap-2 py-1.5 pl-5 text-left text-xs" onClick={onOpen}><span className="w-12 shrink-0 font-mono text-[10px] font-bold text-emerald-600">{request.method}</span><span className="truncate">{request.name}</span></button><Button size="icon-xs" variant="ghost" className="mr-1 opacity-0 group-hover/request:opacity-100" aria-label={deleteLabel} title={deleteLabel} onClick={onDelete}><Trash2 /></Button></div>;
}

function PairEditor({ rows, label, addLabel, text, keySuggestions, valueSuggestionsByKey, variables, missingVariableLabel, onChange }: { rows: Pair[]; label: string; addLabel: string; text: Labels; keySuggestions?: string[]; valueSuggestionsByKey?: Record<string, string[]>; variables?: Record<string, string>; missingVariableLabel?: string; onChange: (rows: Pair[]) => void }) {
  const update = (id: string, patch: Partial<Pair>) => onChange(rows.map((row) => row.id === id ? { ...row, ...patch } : row));
  return <div>
    <div className="mb-2 flex items-center justify-between"><span className="text-xs font-medium">{label}</span><Button type="button" size="sm" variant="ghost" onClick={() => onChange([...rows, emptyPair()])}><Plus />{text.add}</Button></div>
    <div className="overflow-x-auto rounded-md border"><div className="grid min-w-[620px] grid-cols-[32px_1fr_1fr_1fr_36px] border-b bg-muted/30 px-2 py-2 text-[10px] font-medium text-muted-foreground"><span /><span>{text.key}</span><span>{text.value}</span><span>{text.description}</span><span /></div>
      {rows.map((row) => { const valueSuggestions = valueSuggestionsByKey?.[row.key.trim().toLowerCase()]; const keyHint = variableFieldHint(row.key, variables ?? {}, missingVariableLabel ?? "Not set in the current environment"); const valueHint = variableFieldHint(row.value, variables ?? {}, missingVariableLabel ?? "Not set in the current environment"); const keyClass = "h-8 border-0 shadow-none"; const valueClass = "h-8 border-0 shadow-none"; return <div key={row.id} className="grid min-w-[620px] grid-cols-[32px_1fr_1fr_1fr_36px] items-center gap-1 border-b px-2 py-1 last:border-0"><Checkbox checked={row.enabled} onCheckedChange={(checked) => update(row.id, { enabled: checked === true })} aria-label={text.add} />{keySuggestions ? <AutocompleteInput value={row.key} suggestions={keySuggestions} aria-label={text.key} placeholder={text.key} className={keyClass} variables={variables} missingVariableLabel={missingVariableLabel} title={keyHint.title} onChange={(key) => update(row.id, { key })} /> : <VariableInput className={keyClass} variables={variables ?? {}} missingVariableLabel={missingVariableLabel ?? "Not set in the current environment"} placeholder={text.key} value={row.key} onChange={(event) => update(row.id, { key: event.target.value })} />}{valueSuggestions ? <AutocompleteInput value={row.value} suggestions={valueSuggestions} aria-label={text.value} placeholder={text.value} className={valueClass} variables={variables} missingVariableLabel={missingVariableLabel} title={valueHint.title} onChange={(value) => update(row.id, { value })} /> : <VariableInput className={valueClass} variables={variables ?? {}} missingVariableLabel={missingVariableLabel ?? "Not set in the current environment"} placeholder={text.value} value={row.value} onChange={(event) => update(row.id, { value: event.target.value })} />}<Input className="h-8 border-0 shadow-none" placeholder={text.description} value={row.description} onChange={(event) => update(row.id, { description: event.target.value })} /><Button size="icon-xs" variant="ghost" aria-label={text.remove} onClick={() => onChange(rows.filter((item) => item.id !== row.id))}><X /></Button></div>; })}
      {!rows.length && <div className="px-3 py-4 text-center text-xs text-muted-foreground">{text.emptyRows}</div>}
    </div>
  </div>;
}

function AutocompleteInput({ value, suggestions, onChange, variables, missingVariableLabel, ...inputProps }: { value: string; suggestions: string[]; onChange: (value: string) => void; variables?: Record<string, string>; missingVariableLabel?: string; className?: string; placeholder?: string; title?: string; "aria-label"?: string }) {
  const matches = suggestions.filter((suggestion) => suggestion.toLowerCase().includes(value.trim().toLowerCase()));
  const [scrollLeft, setScrollLeft] = useState(0);
  const hint = variableFieldHint(value, variables ?? {}, missingVariableLabel ?? "Not set in the current environment");
  return <BaseCombobox.Root items={suggestions} filteredItems={matches} value={value} inputValue={value} onInputValueChange={onChange} onValueChange={(next) => { if (typeof next === "string") onChange(next); }} autoHighlight openOnInputClick>
    <VariableHint content={hint.title} className="relative block w-full min-w-0"><BaseCombobox.Input {...inputProps} title={undefined} onScroll={(event) => setScrollLeft(event.currentTarget.scrollLeft)} className={`h-8 w-full min-w-0 rounded-lg border border-input bg-transparent px-2.5 py-1 text-sm outline-none transition-colors placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 ${inputProps.className ?? ""}`} />{hint.title && <span aria-hidden="true" className={`pointer-events-none absolute inset-0 z-10 flex items-center overflow-hidden whitespace-pre px-2.5 py-1 text-sm ${inputProps.className ?? ""}`} style={{ transform: `translateX(${-scrollLeft}px)` }}><VariableText value={value} variables={variables ?? {}} /></span>}</VariableHint>
    <BaseCombobox.Portal>
      <BaseCombobox.Positioner side="bottom" align="start" sideOffset={4} className="isolate z-50 w-(--anchor-width)">
        <BaseCombobox.Popup style={{ maxHeight: "min(16rem, var(--available-height))" }} className="w-(--anchor-width) overflow-y-auto rounded-lg bg-popover p-1 text-popover-foreground shadow-md ring-1 ring-foreground/10">
          <BaseCombobox.List>{matches.map((suggestion) => <BaseCombobox.Item key={suggestion} value={suggestion} className="relative flex w-full cursor-default items-center gap-2 rounded-md px-2 py-1.5 text-sm outline-none data-highlighted:bg-accent data-highlighted:text-accent-foreground">{suggestion}<BaseCombobox.ItemIndicator className="ml-auto"><Check className="size-4" /></BaseCombobox.ItemIndicator></BaseCombobox.Item>)}<BaseCombobox.Empty className="px-2 py-2 text-xs text-muted-foreground">No matching suggestions</BaseCombobox.Empty></BaseCombobox.List>
        </BaseCombobox.Popup>
      </BaseCombobox.Positioner>
    </BaseCombobox.Portal>
  </BaseCombobox.Root>;
}
