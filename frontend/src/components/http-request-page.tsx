import { Alert, Center, Code, FileButton, Loader } from "@mantine/core";
import { useElementSize } from "@mantine/hooks";
import { Branch, BranchList } from "./branch";
import {
  Button,
  List,
  NavLink,
  Card,
  Group,
  Text,
  Select,
  TextInput,
  Badge,
  Textarea,
  Menu,
  Tabs,
  Checkbox,
  HoverCard,
  Autocomplete,
  Modal,
  Stack,
  Splitter,
  Box,
  ActionIcon,
  Input,
} from "@mantine/core";
import { toast } from "@/components/toast";
import {
  useEffect,
  useCallback,
  useMemo,
  useRef,
  useState,
  createContext,
  useContext,
  type ComponentProps,
  type CSSProperties,
  type PointerEvent,
  type ReactNode,
} from "react";
import { useNavigate } from "react-router-dom";
import {
  Activity,
  Ellipsis,
  Check,
  Globe,
  Braces,
  GripVertical,
  Copy,
  Download,
  FilePlus2,
  FolderPlus,
  History,
  PanelLeft,
  Pencil,
  Plus,
  Save,
  Send,
  Settings2,
  Trash2,
  Library,
  Folder,
  X,
} from "lucide-react";
import { api } from "@/lib/client-api";
import { extractPathParameterNames, resolvePathParameters } from "@/lib/http-path-params";
import { httpMethodBadge } from "@/lib/http-method-badge";
import { usePreferences } from "@/lib/preferences";
import { SyntaxCode, SyntaxTextarea, type BodySyntax } from "@/components/syntax-code";
import { ConfirmDialog, PromptDialog } from "@/components/managed-dialog";
import type { OpenApiImportSource } from "@/lib/openapi-import";

type Pair = {
  id: string;
  enabled: boolean;
  key: string;
  value: string;
  description: string;
  fieldType?: "text" | "file";
  valueType?: string;
  multiple?: boolean;
  required?: boolean;
  fileName?: string;
  fileContentType?: string;
};
type AuthType = "none" | "bearer" | "basic" | "api-key";
type RequestAuthType = AuthType | "inherit";
type CollectionAuth = {
  type: AuthType;
  authValue: string;
  authPassword: string;
  apiKeyName: string;
  apiKeyValue: string;
  apiKeyLocation: "header" | "query";
};
type CollectionSettings = { headers: Pair[]; auth: CollectionAuth };
type Draft = {
  name: string;
  method: string;
  url: string;
  description: string;
  pathParams: Pair[];
  params: Pair[];
  headers: Pair[];
  auth: RequestAuthType;
  authValue: string;
  authPassword: string;
  apiKeyName: string;
  apiKeyValue: string;
  apiKeyLocation: "header" | "query";
  bodyMode: "none" | "json" | "xml" | "text" | "form-urlencoded" | "form-data" | "binary";
  body: string;
  bodyFileName: string;
  formParams: Pair[];
};
type SavedRequest = Draft & {
  id: string;
  savedAt: string;
  folderId?: string;
  folderPath?: string;
  order?: number;
};
type SavedDropTarget = { kind: "root" } | { kind: "folder"; folderId: string } | { kind: "request"; requestId: string };
type RequestFolder = {
  id: string;
  name: string;
  parentId?: string;
  order: number;
  openApiSource?: OpenApiImportSource;
};
type Collection = {
  id: string;
  name: string;
  requests: SavedRequest[];
  folders?: RequestFolder[];
  openApiSource?: OpenApiImportSource;
  settings?: CollectionSettings;
};
type ImportSummary = {
  total: number;
  added: number;
  updated: number;
  removed: number;
  baseUrl?: string;
  changes: Record<"added" | "updated" | "removed", string[]>;
};
type ImportResult = ImportSummary & {
  requests: SavedRequest[];
  folders: RequestFolder[];
  managedFolderIds: string[];
  removedIds: string[];
  removedFolderIds: string[];
};
type ImportPreview = ImportSummary & {
  document: unknown;
  sourceUrl: string;
  auth?: OpenApiImportSource["basicAuth"];
};

type OpenAPIParseResult = {
  document?: unknown;
  missingReferences?: string[];
};

function importSnapshot(collection: Collection, folderId: string, sourceUrl: string, document: unknown) {
  const folders = collection.folders ?? [];
  const source = folderId ? folders.find((item) => item.id === folderId)?.openApiSource : collection.openApiSource;
  const children = new Map<string, string[]>();
  for (const folder of folders) {
    if (folder.openApiSource) continue;
    const parent = folder.parentId ?? "";
    const siblings = children.get(parent) ?? [];
    siblings.push(folder.id);
    children.set(parent, siblings);
  }
  const scope = new Set([folderId]);
  for (const id of scope) for (const child of children.get(id) ?? []) scope.add(child);
  return {
    document,
    sourceUrl,
    folderId,
    folders: folders.map(({ id, name, parentId, order, openApiSource }) => ({
      id,
      name,
      parentId,
      order,
      linked: Boolean(openApiSource),
    })),
    managedFolderIds: source?.managedFolderIds ?? [],
    requests: collection.requests
      .filter((request) => scope.has(request.folderId ?? ""))
      .map((request) => ({
        ...request,
        authValue: undefined,
        authPassword: undefined,
        apiKeyValue: undefined,
      })),
  };
}

function applyImportResult(
  collection: Collection,
  folderId: string,
  preview: ImportPreview,
  result: ImportResult,
): Collection {
  const source: OpenApiImportSource = {
    url: preview.sourceUrl,
    syncedAt: new Date().toISOString(),
    managedFolderIds: result.managedFolderIds,
    ...(preview.auth ? { basicAuth: preview.auth } : {}),
  };
  const removed = new Set(result.removedIds);
  const deletedFolders = new Set(result.removedFolderIds);
  const incoming = new Map(result.requests.map((item) => [item.id, item]));
  const requests = collection.requests
    .filter((item) => !removed.has(item.id))
    .map((previous) => {
      const next = incoming.get(previous.id);
      if (!next) return previous;
      incoming.delete(previous.id);
      if (next.auth === previous.auth) {
        if (next.auth === "basic" || next.auth === "bearer") next.authValue = previous.authValue;
        if (next.auth === "basic") next.authPassword = previous.authPassword;
        if (
          next.auth === "api-key" &&
          next.apiKeyLocation === previous.apiKeyLocation &&
          next.apiKeyName === previous.apiKeyName
        )
          next.apiKeyValue = previous.apiKeyValue;
      }
      return next;
    });
  const folders = (collection.folders ?? [])
    .filter((item) => !deletedFolders.has(item.id))
    .map((item) => (item.id === folderId ? { ...item, openApiSource: source } : item));
  return {
    ...collection,
    folders: [...folders, ...result.folders],
    requests: [...requests, ...incoming.values()].map((request) => normalizeDraft(request)),
    openApiSource: folderId ? collection.openApiSource : source,
  };
}

type Environment = { id: string; name: string; variables: Pair[]; sendLocation?: "browser" | "server" };
type Project = { id: string; name: string };
type ResponseData = {
  status: number;
  statusText: string;
  headers: Record<string, string>;
  durationMs: number;
  size: number;
  body: string;
  truncated: boolean;
  finalUrl: string;
};
type HistoryEntry = { id: string; request: Draft; response: ResponseData; createdAt: string };
type RequestTab = {
  id: string;
  request: Draft;
  response: ResponseData | null;
  savedRef?: { collectionId: string; requestId: string };
  sourceHistoryId?: string;
};
type ImportedItem = {
  name?: string;
  request?: {
    description?: string | { content?: string };
    method?: string;
    url?:
      | string
      | {
          raw?: string;
          query?: Array<{ key?: string; value?: string; disabled?: boolean; description?: string }>;
        };
    header?: Array<{ key?: string; value?: string; disabled?: boolean; description?: string }>;
    auth?: {
      type?: string;
      bearer?: Array<{ key?: string; value?: string }>;
      basic?: Array<{ key?: string; value?: string }>;
      apikey?: Array<{ key?: string; value?: string; in?: string }>;
    };
    body?: {
      mode?: string;
      raw?: string;
      file?: { src?: string };
      urlencoded?: Array<{
        key?: string;
        value?: string;
        disabled?: boolean;
        description?: string;
        type?: string;
        src?: string;
      }>;
      formdata?: Array<{
        key?: string;
        value?: string;
        disabled?: boolean;
        description?: string;
        type?: string;
        src?: string;
      }>;
      options?: { raw?: { language?: string } };
    };
  };
  item?: ImportedItem[];
};
type PostmanAuth = NonNullable<NonNullable<ImportedItem["request"]>["auth"]>;
type PostmanNode = { name: string; item?: PostmanNode[]; request?: unknown };

const methods = ["GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "TRACE", "CONNECT"];
function methodBadge(method: string) {
  const badge = httpMethodBadge(method);
  return (
    <span
      aria-label={badge.fullLabel}
      title={badge.fullLabel}
      style={{
        width: 36,
        height: 20,
        flex: "0 0 36px",
        display: "inline-flex",
        alignItems: "center",
        justifyContent: "center",
        textAlign: "center",
        color: badge.color,
        fontFamily: "inherit",
        fontSize: "var(--mantine-font-size-xs)",
        fontWeight: 700,
        lineHeight: 1,
        whiteSpace: "nowrap",
        boxSizing: "border-box",
      }}
    >
      {badge.label}
    </span>
  );
}
const commonHeaders = [
  "Accept",
  "Accept-CH",
  "Accept-Encoding",
  "Accept-Language",
  "Accept-Patch",
  "Accept-Post",
  "Accept-Ranges",
  "Access-Control-Allow-Credentials",
  "Access-Control-Allow-Headers",
  "Access-Control-Allow-Methods",
  "Access-Control-Allow-Origin",
  "Access-Control-Expose-Headers",
  "Access-Control-Max-Age",
  "Access-Control-Request-Headers",
  "Access-Control-Request-Method",
  "Authorization",
  "Cache-Control",
  "Connection",
  "Content-Disposition",
  "Content-Encoding",
  "Content-Language",
  "Content-Length",
  "Content-Location",
  "Content-Range",
  "Content-Security-Policy",
  "Content-Type",
  "Cookie",
  "DNT",
  "ETag",
  "Expect",
  "Forwarded",
  "Host",
  "If-Match",
  "If-Modified-Since",
  "If-None-Match",
  "If-Range",
  "If-Unmodified-Since",
  "Keep-Alive",
  "Max-Forwards",
  "Origin",
  "Pragma",
  "Prefer",
  "Priority",
  "Proxy-Authorization",
  "Range",
  "Referer",
  "Retry-After",
  "Sec-Fetch-Dest",
  "Sec-Fetch-Mode",
  "Sec-Fetch-Site",
  "Sec-Fetch-User",
  "TE",
  "Trailer",
  "Transfer-Encoding",
  "Upgrade",
  "User-Agent",
  "Vary",
  "Via",
  "Warning",
  "X-API-Key",
  "X-Forwarded-For",
  "X-Forwarded-Host",
  "X-Forwarded-Proto",
  "X-Request-ID",
  "X-Requested-With",
  "X-Correlation-ID",
];
const commonHeaderValues: Record<string, string[]> = {
  accept: [
    "*/*",
    "application/json",
    "application/xml",
    "text/plain",
    "text/html",
    "application/pdf",
    "image/avif,image/webp,image/apng,image/svg+xml,image/*,*/*;q=0.8",
  ],
  "accept-encoding": ["gzip, deflate, br", "gzip, deflate", "identity"],
  "accept-language": ["en-US,en;q=0.9", "zh-CN,zh;q=0.9,en;q=0.8", "zh-TW,zh;q=0.9,en;q=0.8"],
  "accept-patch": [
    "application/json",
    "application/xml",
    "application/merge-patch+json",
    "application/json-patch+json",
  ],
  "accept-post": [
    "application/json",
    "application/xml",
    "application/x-www-form-urlencoded",
    "multipart/form-data",
  ],
  "accept-ranges": ["bytes", "none"],
  authorization: ["Bearer ", "Basic ", "Digest ", "Token "],
  "cache-control": [
    "no-cache",
    "no-store",
    "max-age=0",
    "max-age=3600",
    "public, max-age=86400",
    "private, no-cache",
  ],
  connection: ["keep-alive", "close"],
  "content-disposition": ['form-data; name="file"', "attachment", "inline"],
  "content-encoding": ["gzip", "br", "deflate", "identity"],
  "content-language": ["en", "en-US", "zh-CN", "zh-TW"],
  "content-range": ["bytes 0-999/1000", "bytes */1000"],
  "content-type": [
    "application/json",
    "application/json; charset=utf-8",
    "application/xml",
    "application/xml; charset=utf-8",
    "text/plain; charset=utf-8",
    "text/html; charset=utf-8",
    "text/css; charset=utf-8",
    "text/csv; charset=utf-8",
    "application/x-www-form-urlencoded",
    "multipart/form-data",
    "application/octet-stream",
    "application/pdf",
    "application/zip",
    "application/graphql",
  ],
  dnt: ["1", "0"],
  expect: ["100-continue"],
  "if-match": ["*", '"etag-value"'],
  "if-none-match": ["*", '"etag-value"'],
  "if-range": ['"etag-value"'],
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
  en: {
    collections: "Collections",
    history: "History",
    newRequest: "New request",
    noActiveRequest: "Create a request or select an existing request to get started.",
    collectionActions: "Collection actions",
    collectionSettings: "Collection settings",
    collectionSettingsHint: "These headers and authorization apply to requests in this collection.",
    inheritParent: "Inherit from collection",
    inheritedAuthHint: "Uses the authorization configured for this request’s collection.",
    newCollection: "New collection",
    emptyCollections: "Save requests into collections to keep them organized.",
    emptyHistory: "Sent requests will appear here.",
    emptyRows: "No rows yet. Add a row to get started.",
    method: "Method",
    customMethod: "Custom method",
    url: "Enter request URL",
    requestDescription: "Request description",
    requestDescriptionPlaceholder: "Describe what this request does",
    send: "Send",
    sending: "Sending…",
    save: "Save",
    copyCurl: "Copy as cURL",
    params: "Params",
    headers: "Headers",
    auth: "Authorization",
    body: "Body",
    none: "None",
    bearer: "Bearer token",
    basic: "Basic auth",
    apiKey: "API key",
    username: "Username",
    password: "Password",
    token: "Token",
    key: "Key",
    value: "Value",
    description: "Description",
    add: "Add",
    rawJson: "JSON",
    rawXml: "XML",
    rawText: "Text",
    binary: "Binary (file)",
    paramType: "Type",
    stringType: "String",
    integerType: "Integer",
    numberType: "Number",
    booleanType: "Boolean",
    fileType: "File",
    invalidParam: "Invalid parameter value",
    addFile: "Add file",
    chooseFile: "Choose file",
    noFile: "No file selected",
    fileRequired: "Choose a file for the request body",
    noBody: "This request does not have a body.",
    response: "Response",
    responseBody: "Body",
    responseHeaders: "Headers",
    pretty: "Pretty",
    raw: "Raw",
    noResponse: "Send a request to see the response.",
    status: "Status",
    time: "Time",
    size: "Size",
    copy: "Copy response",
    deleteCollection: "Delete collection",
    createCollectionPrompt: "Collection name",
    saveRequestPrompt: "Request name",
    selectCollection: "Select a collection",
    confirmDelete: "Delete this collection and its saved requests?",
    requestFailed: "Request failed",
    saved: "Request saved",
    created: "Collection created",
    deleted: "Collection deleted",
    noCollections: "Create a collection first",
    import: "Import collection",
    importOpenApi: "Import OpenAPI",
    syncOpenApi: "Sync OpenAPI",
    openApiUrl: "OpenAPI document URL",
    chooseOpenApiFile: "Choose JSON or YAML file",
    openApiTarget: "Import into",
    openApiCollection: "Collection",
    openApiFolder: "Folder",
    rootFolder: "Collection root",
    openApiPreview: "Preview changes",
    openApiApply: "Apply sync",
    openApiLoading: "Loading and comparing…",
    openApiAdded: "Added",
    openApiUpdated: "Updated",
    openApiRemoved: "Removed",
    openApiSynced: "OpenAPI sync complete",
    openApiInvalid: "Could not read a valid OpenAPI document",
    openApiFetchFailed:
      "Browser download failed. Check the URL, network and CORS settings, or import a local file.",
    basicAuth: "Use Basic auth",
    export: "Export collection",
    rawHeaders: "Response headers",
    requestTab: "Request",
    cancel: "Cancel",
    remove: "Remove",
    pathParams: "Path parameters",
    noPathParams: "Add {name} placeholders to the URL path to configure them here.",
    query: "Query parameters",
    close: "Close tab",
    variableHint: "Variables like {{baseUrl}} are supported in URL and values.",
    truncated: "Response body truncated at 20 MB",
    loadFailed: "Could not load saved request data",
    urlInvalid: "Enter a valid URL",
    collectionImported: "Collection imported",
    requestBody: "Request body",
    responseEmpty: "Empty response body",
    addHeader: "Add header",
    addParam: "Add parameter",
    search: "Filter collections",
  },
  "zh-CN": {
    collections: "集合",
    history: "历史记录",
    newRequest: "新建请求",
    noActiveRequest: "新建请求，或选择一个已有请求。",
    collectionActions: "集合操作",
    collectionSettings: "集合配置",
    collectionSettingsHint: "这些请求头和认证设置会应用于此集合中的请求。",
    inheritParent: "继承集合配置",
    inheritedAuthHint: "使用此请求所属集合中配置的认证方式。",
    newCollection: "新建集合",
    emptyCollections: "将请求保存到集合中，方便整理和复用。",
    emptyHistory: "发送过的请求会显示在这里。",
    emptyRows: "还没有数据行，点击添加开始填写。",
    method: "方法",
    customMethod: "自定义方法",
    url: "输入请求 URL",
    requestDescription: "请求描述",
    requestDescriptionPlaceholder: "说明此请求的用途",
    send: "发送",
    sending: "发送中…",
    save: "保存",
    copyCurl: "复制为 cURL",
    params: "参数",
    headers: "请求头",
    auth: "授权",
    body: "请求体",
    none: "无",
    bearer: "Bearer 令牌",
    basic: "Basic 认证",
    apiKey: "API 密钥",
    username: "用户名",
    password: "密码",
    token: "令牌",
    key: "键",
    value: "值",
    description: "说明",
    add: "添加",
    rawJson: "JSON",
    rawXml: "XML",
    rawText: "文本",
    binary: "二进制（文件）",
    paramType: "类型",
    stringType: "字符串",
    integerType: "整数",
    numberType: "数字",
    booleanType: "布尔值",
    fileType: "文件",
    invalidParam: "参数值与类型不符",
    addFile: "添加文件",
    chooseFile: "选择文件",
    noFile: "未选择文件",
    fileRequired: "请先选择请求体所需的文件",
    noBody: "此请求没有请求体。",
    response: "响应",
    responseBody: "响应体",
    responseHeaders: "响应头",
    pretty: "格式化",
    raw: "原始",
    noResponse: "发送请求后查看响应。",
    status: "状态",
    time: "耗时",
    size: "大小",
    copy: "复制响应",
    deleteCollection: "删除集合",
    createCollectionPrompt: "集合名称",
    saveRequestPrompt: "请求名称",
    selectCollection: "选择集合",
    confirmDelete: "删除此集合及其中保存的请求？",
    requestFailed: "请求失败",
    saved: "请求已保存",
    created: "集合已创建",
    deleted: "集合已删除",
    noCollections: "请先创建集合",
    import: "导入集合",
    importOpenApi: "导入 OpenAPI",
    syncOpenApi: "同步 OpenAPI",
    openApiUrl: "OpenAPI 文档 URL",
    chooseOpenApiFile: "选择 JSON 或 YAML 文件",
    openApiTarget: "导入到",
    openApiCollection: "集合",
    openApiFolder: "文件夹",
    rootFolder: "集合根目录",
    openApiPreview: "预览变更",
    openApiApply: "应用同步",
    openApiLoading: "正在读取并比对…",
    openApiAdded: "新增",
    openApiUpdated: "更新",
    openApiRemoved: "删除",
    openApiSynced: "OpenAPI 同步完成",
    openApiInvalid: "无法读取有效的 OpenAPI 文档",
    openApiFetchFailed: "浏览器下载失败，请检查地址、网络及跨域设置，或改用本地文件导入。",
    basicAuth: "使用 Basic 认证",
    export: "导出集合",
    rawHeaders: "响应头",
    requestTab: "请求",
    cancel: "取消",
    remove: "移除",
    pathParams: "路径参数",
    noPathParams: "在 URL 路径中添加 {name} 这样的变量后，会在这里自动列出。",
    query: "查询参数",
    close: "关闭标签",
    variableHint: "URL 和参数值支持 {{baseUrl}} 这样的变量。",
    truncated: "响应体已截断（上限 20 MB）",
    loadFailed: "无法加载已保存的请求数据",
    urlInvalid: "请输入有效 URL",
    collectionImported: "集合已导入",
    requestBody: "请求体",
    responseEmpty: "响应体为空",
    addHeader: "添加请求头",
    addParam: "添加参数",
    search: "筛选集合",
  },
  "zh-TW": {
    collections: "集合",
    history: "歷史記錄",
    newRequest: "新增請求",
    noActiveRequest: "新增請求，或選擇一個現有請求。",
    collectionActions: "集合操作",
    collectionSettings: "集合設定",
    collectionSettingsHint: "這些請求標頭和驗證設定會套用至此集合中的請求。",
    inheritParent: "繼承集合設定",
    inheritedAuthHint: "使用此請求所屬集合中設定的驗證方式。",
    newCollection: "新增集合",
    emptyCollections: "將請求儲存至集合，方便整理和重複使用。",
    emptyHistory: "已傳送的請求會顯示在這裡。",
    emptyRows: "目前沒有資料列，新增一列即可開始。",
    method: "方法",
    customMethod: "自訂方法",
    url: "輸入請求 URL",
    requestDescription: "請求描述",
    requestDescriptionPlaceholder: "說明此請求的用途",
    send: "傳送",
    sending: "傳送中…",
    save: "儲存",
    copyCurl: "複製為 cURL",
    params: "參數",
    headers: "請求標頭",
    auth: "授權",
    body: "請求本文",
    none: "無",
    bearer: "Bearer 權杖",
    basic: "Basic 驗證",
    apiKey: "API 金鑰",
    username: "使用者名稱",
    password: "密碼",
    token: "權杖",
    key: "鍵",
    value: "值",
    description: "說明",
    add: "新增",
    rawJson: "JSON",
    rawXml: "XML",
    rawText: "文字",
    binary: "二進位（檔案）",
    paramType: "類型",
    stringType: "字串",
    integerType: "整數",
    numberType: "數字",
    booleanType: "布林值",
    fileType: "檔案",
    invalidParam: "參數值與類型不符",
    addFile: "新增檔案",
    chooseFile: "選擇檔案",
    noFile: "未選擇檔案",
    fileRequired: "請先選擇請求本文所需的檔案",
    noBody: "此請求沒有本文。",
    response: "回應",
    responseBody: "回應本文",
    responseHeaders: "回應標頭",
    pretty: "格式化",
    raw: "原始",
    noResponse: "傳送請求後即可查看回應。",
    status: "狀態",
    time: "耗時",
    size: "大小",
    copy: "複製回應",
    deleteCollection: "刪除集合",
    createCollectionPrompt: "集合名稱",
    saveRequestPrompt: "請求名稱",
    selectCollection: "選取集合",
    confirmDelete: "刪除此集合及其中儲存的請求？",
    requestFailed: "請求失敗",
    saved: "請求已儲存",
    created: "集合已建立",
    deleted: "集合已刪除",
    noCollections: "請先建立集合",
    import: "匯入集合",
    importOpenApi: "匯入 OpenAPI",
    syncOpenApi: "同步 OpenAPI",
    openApiUrl: "OpenAPI 文件 URL",
    chooseOpenApiFile: "選擇 JSON 或 YAML 檔案",
    openApiTarget: "匯入至",
    openApiCollection: "集合",
    openApiFolder: "資料夾",
    rootFolder: "集合根目錄",
    openApiPreview: "預覽變更",
    openApiApply: "套用同步",
    openApiLoading: "正在讀取並比對…",
    openApiAdded: "新增",
    openApiUpdated: "更新",
    openApiRemoved: "刪除",
    openApiSynced: "OpenAPI 同步完成",
    openApiInvalid: "無法讀取有效的 OpenAPI 文件",
    openApiFetchFailed: "瀏覽器下載失敗，請檢查網址、網路及跨來源設定，或改用本機檔案匯入。",
    basicAuth: "使用 Basic 驗證",
    export: "匯出集合",
    rawHeaders: "回應標頭",
    requestTab: "請求",
    cancel: "取消",
    remove: "移除",
    pathParams: "路徑參數",
    noPathParams: "在 URL 路徑中加入 {name} 這樣的變數後，會在這裡自動列出。",
    query: "查詢參數",
    close: "關閉分頁",
    variableHint: "URL 和參數值支援 {{baseUrl}} 這類變數。",
    truncated: "回應本文已截斷（上限 20 MB）",
    loadFailed: "無法載入已儲存的請求資料",
    urlInvalid: "請輸入有效 URL",
    collectionImported: "集合已匯入",
    requestBody: "請求本文",
    responseEmpty: "回應本文為空",
    addHeader: "新增標頭",
    addParam: "新增參數",
    search: "篩選集合",
  },
} as const;
type Labels = { [Key in keyof typeof labels.en]: string };

function makeId() {
  return globalThis.crypto?.randomUUID?.() ?? `${Date.now()}-${Math.random().toString(36).slice(2)}`;
}
function formType(row: Pair) {
  if (row.fieldType === "file") return "file";
  return row.valueType === "boolean" || row.valueType === "integer" || row.valueType === "number"
    ? row.valueType
    : "string";
}

function validFormValue(row: Pair, variables: Record<string, string>) {
  if (!row.enabled || !row.key || (!row.value && !row.required)) return true;
  const value = interpolate(row.value, variables).trim();
  switch (formType(row)) {
    case "boolean":
      return value === "true" || value === "false";
    case "integer":
      return /^[+-]?\d+$/.test(value);
    case "number":
      return /^[+-]?(?:\d+\.?\d*|\.\d+)(?:e[+-]?\d+)?$/i.test(value) && Number.isFinite(Number(value));
    default:
      return true;
  }
}

function emptyPair(): Pair {
  return { id: makeId(), enabled: true, key: "", value: "", description: "" };
}
function emptyCollectionSettings(): CollectionSettings {
  return {
    headers: [],
    auth: {
      type: "none",
      authValue: "",
      authPassword: "",
      apiKeyName: "",
      apiKeyValue: "",
      apiKeyLocation: "header",
    },
  };
}
function normalizeCollectionSettings(
  settings?: { headers?: Pair[]; auth?: Partial<CollectionAuth> },
): CollectionSettings {
  const defaults = emptyCollectionSettings();
  return {
    headers: settings?.headers ?? defaults.headers,
    auth: {
      type: settings?.auth?.type ?? defaults.auth.type,
      authValue: settings?.auth?.authValue ?? defaults.auth.authValue,
      authPassword: settings?.auth?.authPassword ?? defaults.auth.authPassword,
      apiKeyName: settings?.auth?.apiKeyName ?? defaults.auth.apiKeyName,
      apiKeyValue: settings?.auth?.apiKeyValue ?? defaults.auth.apiKeyValue,
      apiKeyLocation: settings?.auth?.apiKeyLocation ?? defaults.auth.apiKeyLocation,
    },
  };
}
function newDraft(name = "New Request"): Draft {
  return {
    name,
    method: "GET",
    url: "",
    description: "",
    pathParams: [],
    params: [],
    headers: [],
    auth: "inherit",
    authValue: "",
    authPassword: "",
    apiKeyName: "",
    apiKeyValue: "",
    apiKeyLocation: "header",
    bodyMode: "none",
    body: "",
    bodyFileName: "",
    formParams: [],
  };
}
function syncPathParams(url: string, existing: Pair[] = []): Pair[] {
  const used = new Set<string>();
  return extractPathParameterNames(url).map((key) => {
    const match = existing.find((row) => row.key.trim() === key && !used.has(row.id));
    if (match) {
      used.add(match.id);
      return match;
    }
    return { ...emptyPair(), key };
  });
}
function normalizeDraft<T extends Partial<Draft>>(request: T): T & Draft {
  const normalized = {
    ...newDraft(),
    ...request,
    name: request.name ?? "New Request",
    method: request.method ?? "GET",
    url: request.url ?? "",
    description: request.description ?? "",
    pathParams: request.pathParams ?? [],
    params: request.params ?? [],
    headers: request.headers ?? [],
    auth: request.auth ?? "inherit",
    authValue: request.authValue ?? "",
    authPassword: request.authPassword ?? "",
    apiKeyName: request.apiKeyName ?? "",
    apiKeyValue: request.apiKeyValue ?? "",
    apiKeyLocation: request.apiKeyLocation ?? "header",
    bodyMode: request.bodyMode ?? "none",
    body: request.body ?? "",
    bodyFileName: request.bodyFileName ?? "",
    formParams: request.formParams ?? [],
  } as T & Draft;
  normalized.pathParams = syncPathParams(normalized.url, request.pathParams ?? []);
  return normalized;
}
const draftKeys = Object.keys(newDraft()) as (keyof Draft)[];
const draftDefaults = newDraft();

function draftFields(request: Draft): Draft {
  return Object.fromEntries(draftKeys.map((key) => [key, request[key] ?? draftDefaults[key]])) as Draft;
}

function uniqueRequestTabs(tabs: RequestTab[], preferredTabId = "") {
  const preferredHistoryTab = tabs.find(
    (tab) => tab.id === preferredTabId && tab.sourceHistoryId && !tab.savedRef,
  );
  const lastHistoryTab = [...tabs].reverse().find((tab) => tab.sourceHistoryId && !tab.savedRef);
  const historyTabId = preferredHistoryTab?.id ?? lastHistoryTab?.id;
  const seen = new Set<string>();
  return tabs
    .filter((tab) => {
      if (tab.sourceHistoryId && !tab.savedRef) return tab.id === historyTabId;
      const identity = tab.savedRef
        ? `saved:${tab.savedRef.collectionId}:${tab.savedRef.requestId}`
        : undefined;
      if (!identity) return true;
      if (seen.has(identity)) return false;
      seen.add(identity);
      return true;
    })
    .map((tab) => (tab.savedRef && tab.sourceHistoryId ? { ...tab, sourceHistoryId: undefined } : tab));
}
function arrayBufferToBase64(buffer: ArrayBuffer) {
  const bytes = new Uint8Array(buffer);
  let binary = "";
  for (let offset = 0; offset < bytes.length; offset += 0x8000)
    binary += String.fromCharCode(...bytes.subarray(offset, offset + 0x8000));
  return btoa(binary);
}
type ProjectData = {
  read: <T,>(key: string, fallback: T) => T;
  write: (key: string, value: unknown) => void;
};

const ProjectDataContext = createContext<ProjectData | null>(null);

function useProjectData() {
  const data = useContext(ProjectDataContext);
  if (!data) throw new Error("No active HTTP project data");
  return data;
}

function ProjectDataProvider({ projectId, children }: { projectId: string; children: ReactNode }) {
  const [values, setValues] = useState<Record<string, string> | null>(null);
  const [error, setError] = useState("");
  const pendingWrites = useRef(new Map<string, string>());
  const timers = useRef(new Map<string, ReturnType<typeof setTimeout>>());
  const writeQueues = useRef(new Map<string, Promise<void>>());

  const send = useCallback((key: string, value: string, keepalive = false) => {
    const previous = writeQueues.current.get(key) ?? Promise.resolve();
    const next = previous
      .catch((reason) => console.error("Previous HTTP project data write failed", reason))
      .then(() => api(`/api/projects/${encodeURIComponent(projectId)}/http-data/${encodeURIComponent(key)}`, {
        method: "PUT",
        body: JSON.stringify({ value }),
        keepalive,
      }))
      .then(() => undefined);
    writeQueues.current.set(key, next);
    void next.catch((reason) => console.error("Could not save HTTP project data", reason));
  }, [projectId]);

  const flush = useCallback((key: string, keepalive = false) => {
    const timer = timers.current.get(key);
    if (timer) clearTimeout(timer);
    timers.current.delete(key);
    const value = pendingWrites.current.get(key);
    if (value === undefined) return;
    pendingWrites.current.delete(key);
    send(key, value, keepalive);
  }, [send]);

  useEffect(() => {
    let active = true;
    setValues(null);
    setError("");
    api<{ data: Record<string, string> }>(`/api/projects/${encodeURIComponent(projectId)}/http-data`)
      .then(({ data }) => {
        if (active) setValues(data);
      })
      .catch((reason) => {
        if (active) setError(reason instanceof Error ? reason.message : String(reason));
      });
    return () => {
      active = false;
      for (const key of pendingWrites.current.keys()) flush(key, true);
    };
  }, [projectId, flush]);

  const read = useCallback(<T,>(key: string, fallback: T): T => {
    const value = values?.[key];
    if (value === undefined) return fallback;
    try {
      return JSON.parse(value) as T;
    } catch {
      return fallback;
    }
  }, [values]);

  const write = useCallback((key: string, value: unknown) => {
    const encoded = JSON.stringify(value);
    if (encoded === undefined) return;
    setValues((current) => ({ ...(current ?? {}), [key]: encoded }));
    pendingWrites.current.set(key, encoded);
    const timer = timers.current.get(key);
    if (timer) clearTimeout(timer);
    timers.current.set(key, setTimeout(() => flush(key), 250));
  }, [flush]);

  const contextValue = useMemo(() => ({ read, write }), [read, write]);

  if (error) return <Alert color="red">{error}</Alert>;
  if (!values) return <Center flex={1}><Loader /></Center>;
  return <ProjectDataContext.Provider value={contextValue}>{children}</ProjectDataContext.Provider>;
}
function interpolate(value: string, variables: Record<string, string>) {
  return value.replace(/\{\{\s*([^}]+?)\s*\}\}/g, (match, key: string) => variables[key] ?? match);
}
function setHeaderValue(headers: Record<string, string>, key: string, value: string) {
  const existingKey = Object.keys(headers).find((item) => item.toLowerCase() === key.toLowerCase());
  if (existingKey) delete headers[existingKey];
  headers[key] = value;
}
function applyAuthConfig(
  auth: CollectionAuth,
  headers: Record<string, string>,
  url: URL,
  variables: Record<string, string>,
  skipExistingQueryKey = false,
) {
  const authValue = interpolate(auth.authValue, variables);
  if (auth.type === "bearer" && authValue) setHeaderValue(headers, "Authorization", `Bearer ${authValue}`);
  if (auth.type === "basic")
    setHeaderValue(
      headers,
      "Authorization",
      `Basic ${btoa(unescape(encodeURIComponent(`${authValue}:${interpolate(auth.authPassword, variables)}`)))}`,
    );
  if (auth.type === "api-key" && auth.apiKeyName) {
    const key = interpolate(auth.apiKeyName, variables);
    const value = interpolate(auth.apiKeyValue, variables);
    if (auth.apiKeyLocation === "header") setHeaderValue(headers, key, value);
    else if (!skipExistingQueryKey) url.searchParams.set(key, value);
  }
}
function buildRequestConfiguration(
  request: Draft,
  collection: Collection | undefined,
  variables: Record<string, string>,
  url: URL,
  params: Pair[],
) {
  const headers: Record<string, string> = {};
  const settings = normalizeCollectionSettings(collection?.settings);
  for (const header of settings.headers.filter((item) => item.enabled && item.key))
    setHeaderValue(headers, interpolate(header.key, variables), interpolate(header.value, variables));

  const inheritsAuth = request.auth === "inherit";
  const auth: CollectionAuth = inheritsAuth
    ? settings.auth
    : {
        type: request.auth === "inherit" ? "none" : request.auth,
        authValue: request.authValue,
        authPassword: request.authPassword,
        apiKeyName: request.apiKeyName,
        apiKeyValue: request.apiKeyValue,
        apiKeyLocation: request.apiKeyLocation,
      };
  if (inheritsAuth) {
    const requestHasAuthQueryKey =
      auth.type === "api-key" &&
      auth.apiKeyLocation === "query" &&
      (url.searchParams.has(interpolate(auth.apiKeyName, variables)) ||
        params.some(
          (item) =>
            item.enabled &&
            interpolate(item.key, variables) === interpolate(auth.apiKeyName, variables),
        ));
    applyAuthConfig(auth, headers, url, variables, requestHasAuthQueryKey);
  }

  for (const param of params.filter((item) => item.enabled && item.key))
    url.searchParams.append(interpolate(param.key, variables), interpolate(param.value, variables));
  for (const header of request.headers.filter((item) => item.enabled && item.key))
    setHeaderValue(headers, interpolate(header.key, variables), interpolate(header.value, variables));
  if (!inheritsAuth) applyAuthConfig(auth, headers, url, variables);
  return headers;
}
function variableFieldHint(value: string, variables: Record<string, string>, missingLabel: string) {
  const matches = [...value.matchAll(/\{\{\s*([^}]+?)\s*\}\}/g)];
  if (!matches.length) return { title: undefined, missing: false };
  const details = [...new Set(matches.map((match) => match[1].trim()))].map((name) =>
    Object.hasOwn(variables, name) ? `{{${name}}} = ${variables[name]}` : `{{${name}}}: ${missingLabel}`,
  );
  return {
    title: details.join("\n"),
    missing: matches.some((match) => !Object.hasOwn(variables, match[1].trim())),
  };
}
function VariableHint({ content, children }: { content?: string; children: React.ReactElement }) {
  return content ? (
    <HoverCard withArrow position="top" openDelay={400}>
      <HoverCard.Target>{children}</HoverCard.Target>
      <HoverCard.Dropdown p="xs">
        <Text size="xs" className="whitespace-pre-wrap break-all">
          {content}
        </Text>
      </HoverCard.Dropdown>
    </HoverCard>
  ) : (
    children
  );
}
type Variables = { value: string; variables: Record<string, string>; missingVariableLabel: string };
function VariableInput({
  variables,
  missingVariableLabel,
  ...props
}: ComponentProps<typeof TextInput> & Variables) {
  return (
    <VariableHint content={variableFieldHint(props.value, variables, missingVariableLabel).title}>
      <TextInput {...props} />
    </VariableHint>
  );
}
function VariableTextarea({
  variables,
  missingVariableLabel,
  syntax,
  ...props
}: ComponentProps<typeof Textarea> & Variables & { syntax?: Exclude<BodySyntax, "text"> }) {
  return (
    <VariableHint content={variableFieldHint(props.value, variables, missingVariableLabel).title}>
      {syntax ? (
        <SyntaxTextarea resize="vertical" {...props} syntax={syntax} />
      ) : (
        <Textarea resize="vertical" {...props} />
      )}
    </VariableHint>
  );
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
    if (match) {
      used.add(match.id);
      return match;
    }
    return { ...emptyPair(), key, value: itemValue };
  });
  return { url: `${beforeHash.slice(0, queryAt)}${hash}`, params };
}
function prepareRequestUrl(request: Draft, variables: Record<string, string>) {
  const expanded = interpolate(request.url.trim(), variables);
  const split = splitUrlQuery(expanded, request.params);
  const params =
    split.url === expanded
      ? split.params
      : [
          ...split.params,
          ...request.params.filter(
            (item) =>
              !split.params.some((urlParam) => urlParam.key === item.key && urlParam.value === item.value),
          ),
        ];
  const pathParams = syncPathParams(request.url, request.pathParams ?? []);
  return {
    templateUrl: split.url,
    url: resolvePathParameters(split.url, pathParams, (value) => interpolate(value, variables)),
    params,
    pathParams,
  };
}
function prettyBody(body: string, contentType: string) {
  if (!body || !/json/i.test(contentType)) return body;
  try {
    return JSON.stringify(JSON.parse(body), null, 2);
  } catch {
    return body;
  }
}
function flattenImported(
  items: ImportedItem[],
  parent = "",
): Array<{ name: string; folderPath: string; request: NonNullable<ImportedItem["request"]> }> {
  return items.flatMap((item) => {
    const folderPath = [parent, item.name].filter(Boolean).join(" / ");
    return [
      ...(item.request
        ? [{ name: item.name || "Imported request", folderPath: parent, request: item.request }]
        : []),
      ...(item.item ? flattenImported(item.item, folderPath) : []),
    ];
  });
}
function toPostmanItem(request: SavedRequest) {
  const auth =
    request.auth === "inherit"
      ? undefined
      : toPostmanAuth({
          type: request.auth,
          authValue: request.authValue,
          authPassword: request.authPassword,
          apiKeyName: request.apiKeyName,
          apiKeyValue: request.apiKeyValue,
          apiKeyLocation: request.apiKeyLocation,
        });
  const body =
    request.bodyMode === "none"
      ? undefined
      : request.bodyMode === "binary"
        ? { mode: "file", file: { src: request.bodyFileName } }
        : request.bodyMode === "form-data"
          ? {
              mode: "formdata",
              formdata: request.formParams.map((item) => ({
                key: item.key,
                value: item.value,
                description: item.description,
                disabled: !item.enabled,
                type: item.fieldType ?? "text",
                ...(item.fileName ? { src: item.fileName } : {}),
              })),
            }
          : request.bodyMode === "form-urlencoded"
            ? {
                mode: "urlencoded",
                urlencoded: request.formParams.map((item) => ({
                  key: item.key,
                  value: item.value,
                  description: item.description,
                  disabled: !item.enabled,
                })),
              }
            : {
                mode: "raw",
                raw: request.body,
                options: {
                  raw: {
                    language: request.bodyMode === "json" ? "json" : request.bodyMode === "xml" ? "xml" : "text",
                  },
                },
              };
  return {
    name: request.name,
    request: {
      ...(request.description ? { description: request.description } : {}),
      method: request.method,
      header: request.headers.map((item) => ({
        key: item.key,
        value: item.value,
        description: item.description,
        disabled: !item.enabled,
      })),
      url: {
        raw: request.url,
        query: request.params.map((item) => ({
          key: item.key,
          value: item.value,
          description: item.description,
          disabled: !item.enabled,
        })),
      },
      ...(auth ? { auth } : {}),
      ...(body ? { body } : {}),
    },
  };
}
function toPostmanAuth(auth: CollectionAuth) {
  if (auth.type === "bearer")
    return { type: "bearer", bearer: [{ key: "token", value: auth.authValue, type: "string" }] };
  if (auth.type === "basic")
    return {
      type: "basic",
      basic: [
        { key: "username", value: auth.authValue, type: "string" },
        { key: "password", value: auth.authPassword, type: "string" },
      ],
    };
  if (auth.type === "api-key")
    return {
      type: "apikey",
      apikey: [
        { key: "key", value: auth.apiKeyName, type: "string" },
        { key: "value", value: auth.apiKeyValue, type: "string" },
        { key: "in", value: auth.apiKeyLocation, type: "string" },
      ],
    };
  return { type: "noauth" };
}
function fromPostmanAuth(auth?: PostmanAuth): CollectionAuth {
  const settings = emptyCollectionSettings().auth;
  if (auth?.type === "bearer")
    return {
      ...settings,
      type: "bearer",
      authValue: auth.bearer?.find((item) => item.key === "token")?.value || "",
    };
  if (auth?.type === "basic")
    return {
      ...settings,
      type: "basic",
      authValue: auth.basic?.find((item) => item.key === "username")?.value || "",
      authPassword: auth.basic?.find((item) => item.key === "password")?.value || "",
    };
  if (auth?.type === "apikey")
    return {
      ...settings,
      type: "api-key",
      apiKeyName: auth.apikey?.find((item) => item.key === "key")?.value || "",
      apiKeyValue: auth.apikey?.find((item) => item.key === "value")?.value || "",
      apiKeyLocation: auth.apikey?.find((item) => item.key === "in")?.value === "query" ? "query" : "header",
    };
  return settings;
}
function normalizeCollections(collections: Collection[]): Collection[] {
  return collections.map((collection) => {
    const folders = [...(collection.folders ?? [])];
    const folderForPath = new Map<string, string>();
    for (const request of collection.requests) {
      if (request.folderId || !request.folderPath) continue;
      let parentId: string | undefined;
      const parts = request.folderPath
        .split("/")
        .map((part) => part.trim())
        .filter(Boolean);
      let path = "";
      for (const name of parts) {
        path = path ? `${path}/${name}` : name;
        let folderId =
          folderForPath.get(path) ??
          folders.find((folder) => folder.name === name && folder.parentId === parentId)?.id;
        if (!folderId) {
          folderId = makeId();
          folders.push({
            id: folderId,
            name,
            parentId,
            order: folders.filter((folder) => folder.parentId === parentId).length,
          });
        }
        folderForPath.set(path, folderId);
        parentId = folderId;
      }
      request.folderId = parentId;
      delete request.folderPath;
    }
    return {
      ...collection,
      folders,
      settings: normalizeCollectionSettings(collection.settings),
      requests: collection.requests.map((request, index) =>
        normalizeDraft({ ...request, order: request.order ?? index }),
      ),
    };
  });
}
function isDescendant(folderId: string, ancestorId: string, folders: RequestFolder[]): boolean {
  let parentId = folders.find((folder) => folder.id === folderId)?.parentId;
  while (parentId) {
    if (parentId === ancestorId) return true;
    parentId = folders.find((folder) => folder.id === parentId)?.parentId;
  }
  return false;
}
function normalizeCollectionOrder(collection: Collection): Collection {
  const requests = collection.requests.map((request) => ({ ...request }));
  const folders = (collection.folders ?? []).map((folder) => ({ ...folder }));
  const requestParents = new Set(requests.map((request) => request.folderId));
  const folderParents = new Set(folders.map((folder) => folder.parentId));
  for (const parentId of requestParents)
    requests
      .filter((request) => request.folderId === parentId)
      .sort((a, b) => (a.order ?? 0) - (b.order ?? 0))
      .forEach((request, order) => {
        request.order = order;
      });
  for (const parentId of folderParents)
    folders
      .filter((folder) => folder.parentId === parentId)
      .sort((a, b) => a.order - b.order)
      .forEach((folder, order) => {
        folder.order = order;
      });
  return { ...collection, requests, folders };
}
function toPostmanTree(collection: Collection): PostmanNode[] {
  const folders = collection.folders ?? [];
  const nodesForParent = (parentId?: string): PostmanNode[] => [
    ...folders
      .filter((folder) => folder.parentId === parentId)
      .sort((a, b) => a.order - b.order)
      .map((folder) => ({
        name: folder.name,
        item: [
          ...nodesForParent(folder.id),
          ...collection.requests
            .filter((request) => request.folderId === folder.id)
            .sort((a, b) => (a.order ?? 0) - (b.order ?? 0))
            .map(toPostmanItem),
        ],
      })),
    ...collection.requests
      .filter((request) => !request.folderId && !parentId)
      .sort((a, b) => (a.order ?? 0) - (b.order ?? 0))
      .map(toPostmanItem),
  ];
  return nodesForParent();
}
function formatBytes(size: number) {
  return size < 1024
    ? `${size} B`
    : size < 1024 * 1024
      ? `${(size / 1024).toFixed(1)} KB`
      : `${(size / 1024 / 1024).toFixed(2)} MB`;
}

function ProjectLayout({ children }: { children: (projectId: string) => React.ReactNode }) {
  const { projects, activeProjectId } = usePreferences();
  const activeProject = projects.find((project) => project.id === activeProjectId) ?? projects[0];
  if (!activeProject) return <Center flex={1}><Loader /></Center>;
  return (
    <Stack flex={1} miw={0} p="sm" gap="sm">
      <Box display="flex" flex={1} mih={0}>
        <ProjectDataProvider key={activeProject.id} projectId={activeProject.id}>
          {children(activeProject.id)}
        </ProjectDataProvider>
      </Box>
    </Stack>
  );
}

export function HttpRequestPage() {
  return (
    <ProjectLayout>
      {(projectId) => <ProjectRequestWorkspace key={projectId} />}
    </ProjectLayout>
  );
}

function ProjectRequestWorkspace() {
  const { locale } = usePreferences();
  const navigate = useNavigate();
  const projectData = useProjectData();
  const text: Labels = labels[locale];
  const environmentLabel = locale === "zh-CN" ? "环境" : locale === "zh-TW" ? "環境" : "Environment";
  const requestNameLabel = locale === "zh-CN" ? "请求名称" : locale === "zh-TW" ? "請求名稱" : "Request name";
  const requestNameRequired =
    locale === "zh-CN" ? "请输入请求名称" : locale === "zh-TW" ? "請輸入請求名稱" : "Enter a request name";
  const missingVariableLabel =
    locale === "zh-CN"
      ? "当前环境未设置此变量"
      : locale === "zh-TW"
        ? "目前環境未設定此變數"
        : "Not set in the current environment";
  const renameCollectionLabel =
    locale === "zh-CN" ? "重命名集合" : locale === "zh-TW" ? "重新命名集合" : "Rename collection";
  const stopLabel = locale === "zh-CN" ? "停止" : locale === "zh-TW" ? "停止" : "Stop";
  const deleteRequestConfirmation =
    locale === "zh-CN"
      ? "确定删除这个已保存的请求吗？"
      : locale === "zh-TW"
        ? "確定要刪除此已儲存的請求嗎？"
        : "Delete this saved request?";
  const [collections, setCollections] = useState<Collection[]>(() =>
    normalizeCollections(projectData.read<Collection[]>("collections", [])),
  );
  const [openCollectionItems, setOpenCollectionItems] = useState<Set<string>>(
    () =>
      new Set(
        projectData.read<Collection[]>("collections", []).map((collection) => `collection:${collection.id}`),
      ),
  );
  const [environments, setEnvironments] = useState<Environment[]>(() =>
    projectData.read<Environment[]>("environments", []),
  );
  const [activeEnvironmentId, setActiveEnvironmentId] = useState(() =>
    projectData.read("active-environment", ""),
  );
  const [history, setHistory] = useState<HistoryEntry[]>(() =>
    projectData
      .read<HistoryEntry[]>("history", [])
      .map((entry) => ({ ...entry, request: normalizeDraft(entry.request) })),
  );
  const [tabs, setTabs] = useState<RequestTab[]>(() =>
    uniqueRequestTabs(
      projectData
        .read<RequestTab[]>("tabs", [])
        .map((tab) => ({ ...tab, request: normalizeDraft(tab.request) })),
      projectData.read("active-tab", ""),
    ),
  );
  const { ref: workspaceRef, width: workspaceWidth } = useElementSize<HTMLDivElement>();
  const sideBySide = workspaceWidth >= 760;
  const [binaryFiles, setBinaryFiles] = useState<Record<string, File>>({});
  const [formFiles, setFormFiles] = useState<Record<string, File[]>>({});
  const requestControllerRef = useRef<AbortController | null>(null);
  const [activeTabId, setActiveTabId] = useState(() => projectData.read("active-tab", ""));
  const [section, setSection] = useState<"params" | "headers" | "auth" | "body">("params");
  const [responseSection, setResponseSection] = useState<"body" | "headers">("body");
  const [responseMode, setResponseMode] = useState<"pretty" | "raw">("pretty");
  const [sidebarMode, setSidebarMode] = useState<"collections" | "history">("collections");
  const [mobileSidebarOpen, setMobileSidebarOpen] = useState(false);
  const [sidebarWidth, setSidebarWidth] = useState(288);
  const [busy, setBusy] = useState(false);
  const [filter, setFilter] = useState("");
  const [selectedCollectionId, setSelectedCollectionId] = useState("");
  const [selectedContainer, setSelectedContainer] = useState<{ collectionId: string; folderId?: string } | null>(null);
  const [draggedTreeNode, setDraggedTreeNode] = useState<{ kind: "folder" | "request"; id: string; collectionId: string } | null>(null);
  const [treeDropIndicator, setTreeDropIndicator] = useState<{ key: string; position: "before" | "inside" | "after" } | null>(null);
  const [openApiDialog, setOpenApiDialog] = useState<{
    pendingCollection?: Collection;
    collectionId?: string;
    folderId?: string;
    url?: string;
    basicAuth?: { username: string; password: string };
  } | null>(null);
  const [namePrompt, setNamePrompt] = useState<{
    mode: "collection" | "rename-collection" | "folder" | "rename-folder";
    initialValue: string;
    collectionId?: string;
    folderId?: string;
    parentId?: string;
  } | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<Collection | null>(null);
  const [deleteRequestTarget, setDeleteRequestTarget] = useState<{
    collectionId: string;
    requestId: string;
  } | null>(null);

  useEffect(() => {
    const collectionItems = collections.map((collection) => `collection:${collection.id}`);
    setOpenCollectionItems((current) => new Set([...current, ...collectionItems]));
  }, [collections]);

  const tabStrip = useRef<HTMLDivElement>(null);
  const activeTab = tabs.find((tab) => tab.id === activeTabId);
  const selectedCollection = selectedContainer && !selectedContainer.folderId
    ? collections.find((collection) => collection.id === selectedContainer.collectionId)
    : undefined;
  const selectedRequest = selectedContainer ? undefined : activeTab?.savedRef;
  useEffect(() => {
    const strip = tabStrip.current;
    if (!strip) return;
    if (activeTab?.id === tabs[tabs.length - 1]?.id) strip.scrollLeft = strip.scrollWidth;
    else
      strip
        .querySelector('[role="tab"][aria-selected="true"]')
        ?.scrollIntoView({ block: "nearest", inline: "nearest" });
  }, [activeTab?.id, activeTab?.request.name, tabs.length]);
  const draft = activeTab?.request ?? newDraft();
  const paramCount =
    draft.pathParams.filter((pair) => pair.enabled && pair.key).length +
    draft.params.filter((pair) => pair.enabled && pair.key).length;
  const response = activeTab?.response ?? null;
  const activeEnvironment =
    environments.find((environment) => environment.id === activeEnvironmentId) ?? environments[0];
  useEffect(() => {
    if (!environments.length) {
      const environment: Environment = { id: makeId(), name: "Development", variables: [], sendLocation: "server" };
      setEnvironments([environment]);
      setActiveEnvironmentId(environment.id);
      projectData.write("environments", [environment]);
      projectData.write("active-environment", environment.id);
      return;
    }
    if (!environments.some((environment) => environment.id === activeEnvironmentId)) {
      setActiveEnvironmentId(environments[0].id);
      projectData.write("active-environment", environments[0].id);
    }
  }, [environments, activeEnvironmentId, projectData.write]);
  const variables = useMemo(
    () =>
      Object.fromEntries(
        (activeEnvironment?.variables ?? [])
          .filter((variable) => variable.enabled && variable.key)
          .map((variable) => [variable.key, variable.value]),
      ),
    [activeEnvironment],
  );

  useEffect(() => {
    projectData.write("tabs", tabs);
    projectData.write("active-tab", activeTabId);
  }, [tabs, activeTabId, projectData.write]);

  function persistCollections(next: Collection[]) {
    setCollections(next);
    projectData.write("collections", next);
  }
  function persistHistory(next: HistoryEntry[]) {
    setHistory(next);
    projectData.write("history", next);
  }
  function updateDraft(update: Partial<Draft>) {
    if (!activeTab) return;
    setTabs((current) =>
      current.map((tab) => {
        if (tab.id !== activeTab.id) return tab;
        const request = { ...tab.request, ...update };
        if (update.url !== undefined && update.pathParams === undefined) {
          request.pathParams = syncPathParams(update.url, tab.request.pathParams ?? []);
        }
        return { ...tab, request };
      }),
    );
  }
  function selectBinaryFile(file?: File) {
    if (!activeTab) return;
    if (file) setBinaryFiles((current) => ({ ...current, [activeTab.id]: file }));
    updateDraft({ bodyFileName: file?.name ?? "" });
  }
  function selectFormFiles(pairId: string, files: File[]) {
    setFormFiles((current) => ({ ...current, [pairId]: files }));
  }
  function syncUrlQuery() {
    const split = splitUrlQuery(draft.url, draft.params);
    if (split.url === draft.url) return;
    const extras = draft.params.filter(
      (item) => !split.params.some((urlParam) => urlParam.key === item.key && urlParam.value === item.value),
    );
    updateDraft({ url: split.url, params: [...split.params, ...extras] });
  }
  function addTab(
    request = newDraft(text.newRequest),
    responseData: ResponseData | null = null,
    savedRef?: RequestTab["savedRef"],
    sourceHistoryId?: string,
  ) {
    request = normalizeDraft(request);
    setSelectedContainer(null);
    const existing = savedRef
      ? tabs.find(
          (tab) =>
            tab.savedRef?.collectionId === savedRef.collectionId && tab.savedRef.requestId === savedRef.requestId,
        )
      : sourceHistoryId
        ? tabs.find((tab) => tab.sourceHistoryId && !tab.savedRef)
        : undefined;
    if (existing) {
      if (sourceHistoryId) {
        setTabs((current) =>
          current.map((tab) =>
            tab.id === existing.id
              ? { ...tab, request, response: responseData, savedRef: undefined, sourceHistoryId }
              : tab,
          ),
        );
        setBinaryFiles((current) => {
          const next = { ...current };
          delete next[existing.id];
          return next;
        });
      }
      setActiveTabId(existing.id);
      setSection("params");
      return;
    }
    const id = makeId();
    setTabs((current) => [...current, { id, request, response: responseData, savedRef, sourceHistoryId }]);
    setActiveTabId(id);
    setSection("params");
  }
  function closeTab(id: string) {
    if (id === activeTab?.id) setSelectedContainer(null);
    setBinaryFiles((current) => {
      const next = { ...current };
      delete next[id];
      return next;
    });
    const remaining = tabs.filter((tab) => tab.id !== id);
    setTabs(remaining);
    if (id === activeTabId) setActiveTabId(remaining.at(-1)?.id ?? "");
  }
  function createCollection() {
    setNamePrompt({ mode: "collection", initialValue: "" });
  }
  function renameCollection(collection: Collection) {
    setNamePrompt({ mode: "rename-collection", initialValue: collection.name, collectionId: collection.id });
  }
  function createFolder(collectionId: string, parentId?: string) {
    setNamePrompt({ mode: "folder", initialValue: "", collectionId, parentId });
  }
  function renameFolder(collectionId: string, folder: RequestFolder) {
    setNamePrompt({ mode: "rename-folder", initialValue: folder.name, collectionId, folderId: folder.id });
  }
  function updateCollection(collectionId: string, update: (collection: Collection) => Collection) {
    persistCollections(
      collections.map((collection) => (collection.id === collectionId ? update(collection) : collection)),
    );
  }
  function savedDropPosition(event: React.DragEvent, collection: Collection, target: SavedDropTarget) {
    const source = draggedTreeNode;
    if (!source || source.collectionId !== collection.id) return null;
    const folders = collection.folders ?? [];
    const items = source.kind === "request" ? collection.requests : folders;
    if (!items.some((item) => item.id === source.id)) return null;
    if (target.kind === "root") return "inside";
    const rect = event.currentTarget.getBoundingClientRect();
    const ratio = (event.clientY - rect.top) / rect.height;
    if (target.kind === "request") {
      if (source.kind !== "request" || source.id === target.requestId) return null;
      return ratio <= 0.5 ? "before" : "after";
    }
    if (source.kind === "request") return "inside";
    if (source.id === target.folderId || isDescendant(target.folderId, source.id, folders)) return null;
    return ratio < 0.25 ? "before" : ratio > 0.75 ? "after" : "inside";
  }
  function handleSavedTreeDragOver(
    event: React.DragEvent,
    collection: Collection,
    target: SavedDropTarget,
    key: string,
  ) {
    const position = savedDropPosition(event, collection, target);
    event.dataTransfer.dropEffect = position ? "move" : "none";
    if (!position) {
      setTreeDropIndicator(null);
      return;
    }
    event.preventDefault();
    setTreeDropIndicator((current) => current?.key === key && current.position === position ? current : { key, position });
  }
  function handleTreeDrop(event: React.DragEvent, collection: Collection, target: SavedDropTarget) {
    event.preventDefault();
    event.stopPropagation();
    setTreeDropIndicator(null);
    setDraggedTreeNode(null);
    const source = draggedTreeNode;
    const position = savedDropPosition(event, collection, target);
    if (!source || !position) return;
    if (position === "inside") {
      const key = target.kind === "folder" ? `folder:${target.folderId}` : `collection:${collection.id}`;
      setOpenCollectionItems((current) => new Set(current).add(key));
    }
    const list = collection.requests;
    const folders = collection.folders ?? [];
    if (source.kind === "request") {
      const request = list.find((item) => item.id === source.id);
      if (!request) return;
      const folderId =
        target.kind === "folder"
          ? target.folderId
          : target.kind === "request"
            ? list.find((item) => item.id === target.requestId)?.folderId
            : undefined;
      const targetRequest =
        target.kind === "request" ? list.find((item) => item.id === target.requestId) : undefined;
      if (targetRequest && targetRequest.id === request.id) return;
      const moving = { ...request, folderId, folderPath: undefined };
      const siblings = list
        .filter((item) => item.id !== request.id && item.folderId === folderId)
        .sort((a, b) => (a.order ?? 0) - (b.order ?? 0));
      const insertion =
        targetRequest && targetRequest.folderId === folderId
          ? siblings.findIndex((item) => item.id === targetRequest.id)
          : siblings.length;
      const index = position === "after" ? insertion + 1 : insertion;
      siblings.splice(Math.max(0, index), 0, moving);
      const reordered = new Map(siblings.map((item, order) => [item.id, { ...item, order }]));
      updateCollection(collection.id, (current) =>
        normalizeCollectionOrder({
          ...current,
          requests: current.requests.map((item) => reordered.get(item.id) ?? item),
        }),
      );
      return;
    }
    const folder = folders.find((item) => item.id === source.id);
    if (!folder || target.kind === "request") return;
    const anchor = target.kind === "folder" ? folders.find((item) => item.id === target.folderId) : undefined;
    const parentId = position === "inside" ? anchor?.id : anchor?.parentId;
    const siblings = folders
      .filter((item) => item.id !== folder.id && item.parentId === parentId)
      .sort((a, b) => a.order - b.order);
    const insertion = position === "inside"
      ? siblings.length
      : siblings.findIndex((item) => item.id === anchor?.id) + (position === "after" ? 1 : 0);
    siblings.splice(Math.max(0, insertion), 0, { ...folder, parentId });
    const reordered = new Map(siblings.map((item, order) => [item.id, { ...item, order }]));
    updateCollection(collection.id, (current) =>
      normalizeCollectionOrder({
        ...current,
        folders: (current.folders ?? []).map((item) => reordered.get(item.id) ?? item),
      }),
    );
  }
  const addFolderLabel = locale === "zh-CN" ? "新建文件夹" : locale === "zh-TW" ? "新增資料夾" : "New folder";
  const renameFolderLabel =
    locale === "zh-CN" ? "重命名文件夹" : locale === "zh-TW" ? "重新命名資料夾" : "Rename folder";
  function toggleCollectionItem(key: string) {
    setOpenCollectionItems((current) => {
      const next = new Set(current);
      if (next.has(key)) next.delete(key);
      else next.add(key);
      return next;
    });
  }
  function renderSavedRequest(collection: Collection, request: SavedRequest) {
    return (
      <Branch
        key={request.id}
        label={request.name}
        icon={methodBadge(request.method)}
        iconGap={2}
        dropPosition={treeDropIndicator?.key === `request:${request.id}` ? treeDropIndicator.position : undefined}
        title={`${request.method} ${request.url}`}
        active={selectedRequest?.collectionId === collection.id && selectedRequest.requestId === request.id}
        actions={
          <>
            <Menu.Item
              onClick={() => setDeleteRequestTarget({ collectionId: collection.id, requestId: request.id })}
              leftSection={<Trash2 size={16} />}
            >
              {text.remove}
            </Menu.Item>
          </>
        }
        draggable
        onDragStart={(event) => {
          setDraggedTreeNode({ kind: "request", id: request.id, collectionId: collection.id });
          event.dataTransfer.effectAllowed = "move";
          event.dataTransfer.setData(
            "application/x-http-tree-node",
            JSON.stringify({ kind: "request", id: request.id, collectionId: collection.id }),
          );
        }}
        onDragEnd={() => { setDraggedTreeNode(null); setTreeDropIndicator(null); }}
        onDragOver={(event) => handleSavedTreeDragOver(event, collection, { kind: "request", requestId: request.id }, `request:${request.id}`)}
        onDragLeave={(event) => {
          if (!event.currentTarget.contains(event.relatedTarget as Node | null)) setTreeDropIndicator(null);
        }}
        onDrop={(event) => handleTreeDrop(event, collection, { kind: "request", requestId: request.id })}
        onSelect={() => openSaved(collection.id, request)}
      ></Branch>
    );
  }
  function renderFolder(collection: Collection, folder: RequestFolder): React.ReactNode {
    const folders = collection.folders ?? [];
    const children = folders.filter((item) => item.parentId === folder.id).sort((a, b) => a.order - b.order);
    const requests = collection.requests
      .filter((request) => request.folderId === folder.id)
      .sort((a, b) => (a.order ?? 0) - (b.order ?? 0));
    return (
      <Branch
        key={folder.id}
        label={folder.name}
        icon={<Folder size={16} />}
        active={selectedContainer?.collectionId === collection.id && selectedContainer.folderId === folder.id}
        expanded={openCollectionItems.has(`folder:${folder.id}`)}
        onToggleExpanded={() => toggleCollectionItem(`folder:${folder.id}`)}
        dropPosition={treeDropIndicator?.key === `folder:${folder.id}` ? treeDropIndicator.position : undefined}
        actions={
          <>
            {folder.openApiSource?.url && (
              <Menu.Item
                onClick={() => startOpenApiSync(collection, folder.id)}
                leftSection={<Download size={16} />}
              >
                {text.syncOpenApi}
              </Menu.Item>
            )}
            <Menu.Item
              onClick={() => createFolder(collection.id, folder.id)}
              leftSection={<FolderPlus size={16} />}
            >
              {addFolderLabel}
            </Menu.Item>
            <Menu.Item onClick={() => renameFolder(collection.id, folder)} leftSection={<Pencil size={16} />}>
              {renameFolderLabel}
            </Menu.Item>
          </>
        }
        draggable
        onDragStart={(event) => {
          setDraggedTreeNode({ kind: "folder", id: folder.id, collectionId: collection.id });
          event.dataTransfer.effectAllowed = "move";
          event.dataTransfer.setData(
            "application/x-http-tree-node",
            JSON.stringify({ kind: "folder", id: folder.id, collectionId: collection.id }),
          );
        }}
        onDragEnd={() => { setDraggedTreeNode(null); setTreeDropIndicator(null); }}
        onDragOver={(event) => handleSavedTreeDragOver(event, collection, { kind: "folder", folderId: folder.id }, `folder:${folder.id}`)}
        onDrop={(event) => handleTreeDrop(event, collection, { kind: "folder", folderId: folder.id })}
        onDragLeave={(event) => {
          if (!event.currentTarget.contains(event.relatedTarget as Node | null)) setTreeDropIndicator(null);
        }}
        onSelect={() => {
          setSelectedCollectionId(collection.id);
          setSelectedContainer({ collectionId: collection.id, folderId: folder.id });
        }}
      >
        {children.map((child) => renderFolder(collection, child))}
        {requests.map((request) => renderSavedRequest(collection, request))}
      </Branch>
    );
  }
  function saveRequest() {
    const name = draft.name.trim();
    if (!name) {
      toast.error(requestNameRequired);
      return;
    }
    const savedCollection = collections.find((collection) => collection.id === activeTab?.savedRef?.collectionId);
    const collection = savedCollection ??
      collections.find((item) => item.id === selectedCollectionId) ??
      collections[0] ?? {
        id: makeId(),
        name: locale === "zh-CN" ? "请求" : locale === "zh-TW" ? "請求" : "Requests",
        requests: [],
        settings: emptyCollectionSettings(),
      };
    const existing = collection.requests.find((request) => request.id === activeTab?.savedRef?.requestId);
    const requestId = existing?.id ?? makeId();
    const saved: SavedRequest = {
      ...existing,
      ...draftFields(draft),
      id: requestId,
      name,
      savedAt: new Date().toISOString(),
      folderId: existing?.folderId,
      order: existing?.order ?? collection.requests.filter((request) => !request.folderId).length,
    };
    const nextCollections = collections.some((item) => item.id === collection.id)
      ? collections.map((item) =>
          item.id === collection.id
            ? {
                ...item,
                requests: existing
                  ? item.requests.map((request) => (request.id === requestId ? saved : request))
                  : [...item.requests, saved],
              }
            : item,
        )
      : [...collections, { ...collection, requests: [...collection.requests, saved] }];
    persistCollections(nextCollections);
    if (activeTab)
      setTabs((current) =>
        current.map((tab) =>
          tab.id === activeTab.id
            ? {
                ...tab,
                request: { ...tab.request, name },
                savedRef: { collectionId: collection.id, requestId },
                sourceHistoryId: undefined,
              }
            : tab,
        ),
      );
    setSelectedCollectionId(collection.id);
    setSelectedContainer(null);
    toast.success(text.saved);
  }
  function deleteCollection(collection: Collection) {
    setDeleteTarget(collection);
  }
  function submitName(value: string) {
    if (!namePrompt || !value.trim()) return;
    if (namePrompt.mode === "collection") {
      const collection = {
        id: makeId(),
        name: value.trim(),
        requests: [],
        settings: emptyCollectionSettings(),
      };
      persistCollections([...collections, collection]);
      setSelectedCollectionId(collection.id);
      setSelectedContainer({ collectionId: collection.id });
      toast.success(text.created);
    } else if (namePrompt.mode === "rename-collection") {
      persistCollections(
        collections.map((collection) =>
          collection.id === namePrompt.collectionId ? { ...collection, name: value.trim() } : collection,
        ),
      );
    } else if (namePrompt.mode === "folder" && namePrompt.collectionId) {
      updateCollection(namePrompt.collectionId, (collection) => {
        const folders = collection.folders ?? [];
        return {
          ...collection,
          folders: [
            ...folders,
            {
              id: makeId(),
              name: value.trim(),
              parentId: namePrompt.parentId,
              order: folders.filter((folder) => folder.parentId === namePrompt.parentId).length,
            },
          ],
        };
      });
    } else if (namePrompt.mode === "rename-folder" && namePrompt.collectionId && namePrompt.folderId) {
      updateCollection(namePrompt.collectionId, (collection) => ({
        ...collection,
        folders: (collection.folders ?? []).map((folder) =>
          folder.id === namePrompt.folderId ? { ...folder, name: value.trim() } : folder,
        ),
      }));
    }
    setNamePrompt(null);
  }
  function confirmDeleteCollection() {
    if (!deleteTarget) return;
    persistCollections(collections.filter((item) => item.id !== deleteTarget.id));
    if (selectedCollectionId === deleteTarget.id) setSelectedCollectionId("");
    setDeleteTarget(null);
    toast.success(text.deleted);
  }
  function confirmDeleteRequest() {
    if (!deleteRequestTarget) return;
    persistCollections(
      collections.map((collection) =>
        collection.id === deleteRequestTarget.collectionId
          ? {
              ...collection,
              requests: collection.requests.filter((request) => request.id !== deleteRequestTarget.requestId),
            }
          : collection,
      ),
    );
    setTabs((current) =>
      current.map((tab) =>
        tab.savedRef?.requestId === deleteRequestTarget.requestId ? { ...tab, savedRef: undefined } : tab,
      ),
    );
    setDeleteRequestTarget(null);
  }
  function exportCollection(collection: Collection) {
    const blob = new Blob(
      [
        JSON.stringify(
          {
            info: {
              name: collection.name,
              schema: "https://schema.getpostman.com/json/collection/v2.1.0/collection.json",
            },
            auth: toPostmanAuth(normalizeCollectionSettings(collection.settings).auth),
            item: toPostmanTree(collection),
          },
          null,
          2,
        ),
      ],
      { type: "application/json" },
    );
    const link = document.createElement("a");
    link.href = URL.createObjectURL(blob);
    link.download = `${collection.name.replace(/[^\w-]+/g, "-")}.postman_collection.json`;
    link.click();
    URL.revokeObjectURL(link.href);
  }
  function importCollection(file?: File) {
    if (!file) return;
    void file
      .text()
      .then((raw) => {
        const data = JSON.parse(raw) as { info?: { name?: string }; item?: ImportedItem[]; auth?: PostmanAuth };
        if (!Array.isArray(data.item)) throw new Error(text.loadFailed);
        const importedFolders: RequestFolder[] = [];
        const importedFolderIds = new Map<string, string>();
        const imported: Collection = {
          id: makeId(),
          name: data.info?.name || file.name.replace(/\.json$/i, ""),
          folders: importedFolders,
          settings: { ...emptyCollectionSettings(), auth: fromPostmanAuth(data.auth) },
          requests: flattenImported(data.item).map(({ name, folderPath, request }) => {
            const draft = newDraft();
            const importedUrl = typeof request.url === "string" ? undefined : request.url;
            draft.name = name;
            draft.description =
              typeof request.description === "string"
                ? request.description
                : (request.description?.content ?? "");
            draft.method = request.method || "GET";
            draft.url = typeof request.url === "string" ? request.url : importedUrl?.raw || "";
            if (importedUrl?.query?.length) {
              const [beforeHash, hash = ""] = draft.url.split("#", 2);
              draft.url = `${beforeHash.split("?", 1)[0]}${hash ? `#${hash}` : ""}`;
            }
            draft.pathParams = syncPathParams(draft.url, []);
            draft.body = request.body?.raw || "";
            draft.bodyFileName = request.body?.file?.src?.split(/[\\/]/).pop() || "";
            draft.bodyMode =
              request.body?.mode === "file"
                ? "binary"
                : request.body?.mode === "formdata"
                  ? "form-data"
                  : request.body?.mode === "urlencoded"
                    ? "form-urlencoded"
                    : draft.body
                      ? request.body?.options?.raw?.language === "json" ||
                        request.header?.some(
                          (header) =>
                            header.key?.toLowerCase() === "content-type" &&
                            header.value?.toLowerCase().includes("json"),
                        )
                        ? "json"
                        : request.body?.options?.raw?.language === "xml"
                          ? "xml"
                          : "text"
                      : "none";
            const importedFields =
              request.body?.mode === "formdata" ? request.body.formdata || [] : request.body?.urlencoded || [];
            draft.formParams = importedFields.map((param) => ({
              ...emptyPair(),
              key: param.key || "",
              value: param.value || "",
              description: param.description || "",
              enabled: !param.disabled,
              fieldType: param.type === "file" ? "file" : "text",
              fileName: param.src || "",
            }));
            draft.params = (importedUrl?.query || []).map((param) => ({
              ...emptyPair(),
              key: param.key || "",
              value: param.value || "",
              description: param.description || "",
              enabled: !param.disabled,
            }));
            draft.headers = (request.header || []).map((header) => ({
              ...emptyPair(),
              key: header.key || "",
              value: header.value || "",
              description: header.description || "",
              enabled: !header.disabled,
            }));
            if (request.auth?.type === "bearer") {
              draft.auth = "bearer";
              draft.authValue = request.auth.bearer?.find((item) => item.key === "token")?.value || "";
            }
            if (request.auth?.type === "basic") {
              draft.auth = "basic";
              draft.authValue = request.auth.basic?.find((item) => item.key === "username")?.value || "";
              draft.authPassword = request.auth.basic?.find((item) => item.key === "password")?.value || "";
            }
            if (request.auth?.type === "apikey") {
              draft.auth = "api-key";
              draft.apiKeyName = request.auth.apikey?.find((item) => item.key === "key")?.value || "";
              draft.apiKeyValue = request.auth.apikey?.find((item) => item.key === "value")?.value || "";
              draft.apiKeyLocation =
                request.auth.apikey?.find((item) => item.key === "in")?.value === "query" ? "query" : "header";
            }
            if (request.auth?.type === "noauth") draft.auth = "none";
            let parentId: string | undefined;
            let path = "";
            for (const folderName of folderPath
              .split("/")
              .map((part) => part.trim())
              .filter(Boolean)) {
              path = path ? `${path}/${folderName}` : folderName;
              let folderId = importedFolderIds.get(path);
              if (!folderId) {
                folderId = makeId();
                importedFolderIds.set(path, folderId);
                importedFolders.push({
                  id: folderId,
                  name: folderName,
                  parentId,
                  order: importedFolders.filter((folder) => folder.parentId === parentId).length,
                });
              }
              parentId = folderId;
            }
            return { ...draft, id: makeId(), savedAt: new Date().toISOString(), folderId: parentId };
          }),
        };
        persistCollections([...collections, imported]);
        setSelectedCollectionId(imported.id);
        toast.success(text.collectionImported);
      })
      .catch(() => toast.error(text.loadFailed));
  }
  const importTargets = useMemo(
    () => (openApiDialog?.pendingCollection ? [openApiDialog.pendingCollection] : collections),
    [openApiDialog, collections],
  );

  const targetCollection = collections.find((item) => item.id === selectedCollectionId) ?? collections[0];

  function startOpenApiImport() {
    if (targetCollection) {
      setOpenApiDialog({ collectionId: targetCollection.id });
      return;
    }
    const pendingCollection = {
      id: makeId(),
      name: "OpenAPI",
      requests: [],
      settings: emptyCollectionSettings(),
    };
    setOpenApiDialog({ collectionId: pendingCollection.id, pendingCollection });
  }

  function startOpenApiSync(collection: Collection, folderId?: string) {
    const source = folderId
      ? collection.folders?.find((folder) => folder.id === folderId)?.openApiSource
      : collection.openApiSource;
    if (source?.url)
      setOpenApiDialog({ collectionId: collection.id, folderId, url: source.url, basicAuth: source.basicAuth });
  }
  function applyOpenApiImport(collection: Collection, result: ImportResult, baseUrl?: string) {
    const currentEnvironment =
      environments.find((environment) => environment.id === activeEnvironmentId) ?? environments[0];
    if (!currentEnvironment?.variables.some((variable) => variable.key.trim() === "baseUrl")) {
      const environment = currentEnvironment ?? {
        id: makeId(),
        name: "Development",
        variables: [],
        sendLocation: "server" as const,
      };
      const updatedEnvironment = {
        ...environment,
        variables: [
          ...environment.variables,
          { id: makeId(), enabled: true, key: "baseUrl", value: baseUrl ?? "", description: "" },
        ],
      };
      const nextEnvironments = currentEnvironment
        ? environments.map((item) => (item.id === currentEnvironment.id ? updatedEnvironment : item))
        : [...environments, updatedEnvironment];
      setEnvironments(nextEnvironments);
      projectData.write("environments", nextEnvironments);
      if (!currentEnvironment) {
        setActiveEnvironmentId(updatedEnvironment.id);
        projectData.write("active-environment", updatedEnvironment.id);
      }
    }
    const next = collections.some((item) => item.id === collection.id)
      ? collections.map((item) => (item.id === collection.id ? collection : item))
      : [...collections, collection];
    setCollections(next);
    projectData.write("collections", next);
    const saved = new Map(collection.requests.map((item) => [item.id, item]));
    const removed = new Set(result.removedIds);
    const imported = new Set(result.requests.map((item) => item.id));
    const previous = new Map(
      collections.find((item) => item.id === collection.id)?.requests.map((item) => [item.id, item]),
    );
    setTabs((current) =>
      current.map((tab) => {
        if (tab.savedRef?.collectionId !== collection.id) return tab;
        const id = tab.savedRef.requestId;
        if (!removed.has(id) && !imported.has(id)) return tab;
        const before = previous.get(id);
        if (
          removed.has(id) ||
          !before ||
          JSON.stringify(draftFields(before)) !== JSON.stringify(draftFields(tab.request))
        ) {
          return { ...tab, request: normalizeDraft(draftFields(tab.request)), savedRef: undefined };
        }
        const updated = saved.get(id);
        return updated ? { ...tab, request: normalizeDraft(draftFields(updated)) } : tab;
      }),
    );
    setSelectedCollectionId(collection.id);
    setOpenApiDialog(null);
    toast.success(
      `${text.openApiSynced} · ${text.openApiAdded}: ${result.added} · ${text.openApiUpdated}: ${result.updated} · ${text.openApiRemoved}: ${result.removed}`,
    );
  }
  function validateForm() {
    if (draft.bodyMode !== "form-data" && draft.bodyMode !== "form-urlencoded") return true;
    const invalid = draft.formParams.find((row) => !validFormValue(row, variables));
    if (!invalid) return true;
    toast.error(`${text.invalidParam}: ${invalid.key}`);
    setSection("body");
    return false;
  }

  async function sendRequest() {
    if (!validateForm()) return;
    if (!draft.url.trim()) {
      toast.error(text.urlInvalid);
      return;
    }
    const requestFile = draft.bodyMode === "binary" && activeTab ? binaryFiles[activeTab.id] : undefined;
    if (draft.bodyMode === "binary" && !requestFile) {
      toast.error(text.fileRequired);
      return;
    }
    if (requestFile && requestFile.size > 10 * 1024 * 1024) {
      toast.error("Request body is larger than 10 MB");
      return;
    }
    if (
      draft.bodyMode === "form-data" &&
      draft.formParams.some(
        (param) => param.enabled && param.fieldType === "file" && param.required && !formFiles[param.id]?.length,
      )
    ) {
      toast.error(text.fileRequired);
      return;
    }
    if (
      draft.bodyMode === "form-data" &&
      draft.formParams
        .filter((param) => param.enabled)
        .reduce(
          (size, param) => size + (formFiles[param.id] ?? []).reduce((total, file) => total + file.size, 0),
          0,
        ) >
        10 * 1024 * 1024
    ) {
      toast.error("File upload is larger than 10 MB");
      return;
    }
    const prepared = prepareRequestUrl(draft, variables);
    const { params } = prepared;
    let url: URL;
    try {
      url = new URL(prepared.url);
    } catch {
      toast.error(text.urlInvalid);
      return;
    }
    const requestCollection = collections.find(
      (collection) => collection.id === activeTab?.savedRef?.collectionId,
    );
    const headers = buildRequestConfiguration(draft, requestCollection, variables, url, params);
    let requestBody = "";
    if (draft.bodyMode === "json" && draft.body) {
      requestBody = interpolate(draft.body, variables);
      if (!Object.keys(headers).some((key) => key.toLowerCase() === "content-type"))
        headers["Content-Type"] = "application/json";
    } else if (draft.bodyMode === "xml") {
      requestBody = interpolate(draft.body, variables);
      if (!Object.keys(headers).some((key) => key.toLowerCase() === "content-type"))
        headers["Content-Type"] = "application/xml; charset=utf-8";
    } else if (draft.bodyMode === "text") requestBody = interpolate(draft.body, variables);
    else if (draft.bodyMode === "form-urlencoded") {
      const form = new URLSearchParams();
      draft.formParams
        .filter((param) => param.enabled && param.key && param.fieldType !== "file")
        .forEach((param) => form.append(interpolate(param.key, variables), interpolate(param.value, variables)));
      requestBody = form.toString();
      if (!Object.keys(headers).some((key) => key.toLowerCase() === "content-type"))
        headers["Content-Type"] = "application/x-www-form-urlencoded";
    }
    const requestDraft = {
      ...draft,
      url: prepared.templateUrl,
      params,
      pathParams: prepared.pathParams,
    };
    setBusy(true);
    const controller = new AbortController();
    requestControllerRef.current = controller;
    try {
      const formData: Array<{
        key: string;
        value: string;
        isFile: boolean;
        fileName: string;
        fileContentType: string;
        fileBase64: string;
      }> = [];
      const browserFormData: Array<{ key: string; value?: string; file?: File }> = [];
      for (const param of draft.formParams.filter(
        (item) => draft.bodyMode === "form-data" && item.enabled && item.key,
      )) {
        const key = interpolate(param.key, variables);
        if (param.fieldType === "file") {
          for (const file of formFiles[param.id] ?? []) {
            formData.push({
              key,
              value: "",
              isFile: true,
              fileName: file.name,
              fileContentType: file.type || "application/octet-stream",
              fileBase64: arrayBufferToBase64(await file.arrayBuffer()),
            });
            browserFormData.push({ key, file });
          }
        } else {
          const value = interpolate(param.value, variables);
          formData.push({ key, value, isFile: false, fileName: "", fileContentType: "", fileBase64: "" });
          browserFormData.push({ key, value });
        }
      }
      const bodyBase64 =
        draft.bodyMode === "binary" && requestFile ? arrayBufferToBase64(await requestFile.arrayBuffer()) : "";
      const executionInput = {
        method: draft.method.toUpperCase(),
        url: url.toString(),
        headers,
        body: requestBody,
        bodyMode: draft.bodyMode,
        bodyBase64,
        bodyContentType: requestFile?.type || "application/octet-stream",
        formData,
      };
      let result: ResponseData;
      if (activeEnvironment?.sendLocation === "browser") {
        const browserHeaders = new Headers(headers);
        let browserBody: BodyInit | undefined;
        if (draft.bodyMode === "binary" && requestFile) browserBody = requestFile;
        else if (draft.bodyMode === "form-data") {
          const data = new FormData();
          browserFormData.forEach(({ key, value, file }) =>
            file ? data.append(key, file, file.name) : data.append(key, value ?? ""),
          );
          browserBody = data;
          browserHeaders.delete("Content-Type");
        } else if (draft.bodyMode !== "none") browserBody = requestBody;
        const started = performance.now();
        const response = await fetch(executionInput.url, {
          method: executionInput.method,
          headers: browserHeaders,
          body: browserBody,
          signal: controller.signal,
        });
        const fullBody = await response.text();
        const body = fullBody.slice(0, 20 * 1024 * 1024);
        result = {
          status: response.status,
          statusText: response.statusText,
          headers: Object.fromEntries(response.headers.entries()),
          durationMs: Math.round(performance.now() - started),
          size: new TextEncoder().encode(fullBody).length,
          body,
          truncated: body.length < fullBody.length,
          finalUrl: response.url,
        };
      } else {
        result = await api<ResponseData>("/api/http/execute", {
          method: "POST",
          signal: controller.signal,
          body: JSON.stringify(executionInput),
        });
      }
      const entry: HistoryEntry = {
        id: makeId(),
        request: requestDraft,
        response: result,
        createdAt: new Date().toISOString(),
      };
      persistHistory([entry, ...history].slice(0, 100));
      setTabs((current) => current.map((tab) => (tab.id === activeTab?.id ? { ...tab, response: result } : tab)));
    } catch (error) {
      if (!(error instanceof DOMException && error.name === "AbortError"))
        toast.error(error instanceof Error ? error.message : text.requestFailed);
    } finally {
      requestControllerRef.current = null;
      setBusy(false);
    }
  }
  function openSaved(collectionId: string, request: SavedRequest) {
    addTab({ ...request }, null, { collectionId, requestId: request.id });
    setSelectedCollectionId(collectionId);
    setMobileSidebarOpen(false);
  }
  function openHistory(entry: HistoryEntry) {
    addTab(entry.request, entry.response, undefined, entry.id);
    setMobileSidebarOpen(false);
  }
  async function copyResponse() {
    if (!response) return;
    try {
      await navigator.clipboard.writeText(response.body);
      toast.success(text.copy);
    } catch {
      toast.error(text.copy);
    }
  }
  async function copyCurl() {
    if (!validateForm()) return;
    const quote = (value: string) => `'${value.replace(/'/g, "'\\''")}'`;
    const prepared = prepareRequestUrl(draft, variables);
    const { params } = prepared;
    let url = prepared.url;
    let requestHeaders: Record<string, string> = {};
    try {
      const parsed = new URL(url);
      const requestCollection = collections.find(
        (collection) => collection.id === activeTab?.savedRef?.collectionId,
      );
      requestHeaders = buildRequestConfiguration(draft, requestCollection, variables, parsed, params);
      url = parsed.toString();
    } catch {
      toast.error(text.urlInvalid);
      return;
    }
    const headers = Object.entries(requestHeaders).map(([key, value]) => `-H ${quote(`${key}: ${value}`)}`);
    const hasContentType = Object.keys(requestHeaders).some((key) => key.toLowerCase() === "content-type");
    if (draft.bodyMode === "json" && draft.body && !hasContentType)
      headers.push(`-H ${quote("Content-Type: application/json")}`);
    if (draft.bodyMode === "xml" && !hasContentType)
      headers.push(`-H ${quote("Content-Type: application/xml; charset=utf-8")}`);
    if (draft.bodyMode === "form-urlencoded" && !hasContentType)
      headers.push(`-H ${quote("Content-Type: application/x-www-form-urlencoded")}`);
    if (draft.bodyMode === "binary" && !hasContentType)
      headers.push(
        `-H ${quote(`Content-Type: ${activeTab ? binaryFiles[activeTab.id]?.type || "application/octet-stream" : "application/octet-stream"}`)}`,
      );
    if (draft.bodyMode === "form-data") {
      for (let index = headers.length - 1; index >= 0; index--)
        if (/content-type/i.test(headers[index])) headers.splice(index, 1);
    }
    const body =
      draft.bodyMode === "none"
        ? ""
        : draft.bodyMode === "binary"
          ? ` --data-binary @${quote(draft.bodyFileName)}`
          : draft.bodyMode === "form-urlencoded"
            ? ` --data ${quote(new URLSearchParams(draft.formParams.filter((param) => param.enabled && param.key && param.fieldType !== "file").map((param) => [interpolate(param.key, variables), interpolate(param.value, variables)])).toString())}`
            : draft.bodyMode === "form-data"
              ? draft.formParams
                  .filter((param) => param.enabled && param.key)
                  .flatMap((param) =>
                    param.fieldType === "file"
                      ? (formFiles[param.id] ?? []).map(
                          (file) => ` --form ${quote(`${interpolate(param.key, variables)}=@${file.name}`)}`,
                        )
                      : [
                          ` --form-string ${quote(`${interpolate(param.key, variables)}=${interpolate(param.value, variables)}`)}`,
                        ],
                  )
                  .join("")
              : ` --data-raw ${quote(interpolate(draft.body, variables))}`;
    try {
      await navigator.clipboard.writeText(
        `curl -X ${draft.method.toUpperCase()} ${quote(url)} ${headers.join(" ")}${body}`.trim(),
      );
      toast.success(text.copyCurl);
    } catch {
      toast.error(text.copyCurl);
    }
  }

  return (
    <div
      className="relative flex min-h-0 flex-1 gap-0 overflow-hidden"
      style={{ "--http-sidebar-width": `${sidebarWidth}px` } as CSSProperties}
    >
      <Card
        withBorder
        className={`absolute! md:static! inset-y-0 left-0 z-20 w-72 shrink-0 flex-col p-0 md:static md:flex md:w-[var(--http-sidebar-width)] ${mobileSidebarOpen ? "flex" : "hidden"}`}
      >
        <div className="flex flex-wrap items-center justify-between px-2 py-2">
          <ActionIcon
            hiddenFrom="md"
            aria-label={text.close}
            variant="subtle"
            onClick={() => setMobileSidebarOpen(false)}
          >
            <X size={16} />
          </ActionIcon>
          <Tabs
            value={sidebarMode}
            onChange={(value) => value && setSidebarMode(value as "collections" | "history")}
          >
            <Tabs.List>
              <Tabs.Tab value="collections" leftSection={<Braces size={16} />}>
                {text.collections}
              </Tabs.Tab>
              <Tabs.Tab value="history" leftSection={<History size={16} />}>
                {text.history}
              </Tabs.Tab>
            </Tabs.List>
          </Tabs>
          {sidebarMode === "collections" ? (
            <FileButton
              accept="application/json,.json"
              inputProps={{
                onClick: (event) => {
                  event.currentTarget.value = "";
                },
              }}
              onChange={(file) => importCollection(file ?? undefined)}
            >
              {(props) => (
                <Menu position="bottom-end" width={210}>
                  <Menu.Target>
                    <ActionIcon
                      variant="subtle"
                      aria-label={text.collectionActions}
                      title={text.collectionActions}
                    >
                      <Ellipsis size={18} />
                    </ActionIcon>
                  </Menu.Target>
                  <Menu.Dropdown>
                    <Menu.Item leftSection={<Plus size={16} />} onClick={createCollection}>
                      {text.newCollection}
                    </Menu.Item>
                    <Menu.Item
                      leftSection={<FolderPlus size={16} />}
                      disabled={!targetCollection}
                      onClick={() => targetCollection && createFolder(targetCollection.id)}
                    >
                      {addFolderLabel}
                      <Text size="xs" c="dimmed" truncate maw={150}>
                        {targetCollection?.name ?? text.noCollections}
                      </Text>
                    </Menu.Item>
                    <Menu.Divider />
                    <Menu.Item leftSection={<FilePlus2 size={16} />} onClick={props.onClick}>
                      {text.import}
                    </Menu.Item>
                    <Menu.Item leftSection={<Download size={16} />} onClick={startOpenApiImport}>
                      {text.importOpenApi}
                    </Menu.Item>
                  </Menu.Dropdown>
                </Menu>
              )}
            </FileButton>
          ) : (
            <ActionIcon
              size="xs"
              variant="subtle"
              aria-label={text.remove}
              title={text.remove}
              onClick={() => {
                persistHistory([]);
              }}
              disabled={!history.length}
            >
              <Trash2 size={16} />
            </ActionIcon>
          )}
        </div>
        {sidebarMode === "collections" ? (
          <div className="min-h-0 flex-1 overflow-y-auto p-2">
            <TextInput
              className="w-full"
              placeholder={text.search}
              value={filter}
              onChange={(event) => setFilter(event.target.value)}
            />
            <BranchList>
              <Stack gap={0} mt="xs">
                {collections
                  .filter((collection) => collection.name.toLowerCase().includes(filter.toLowerCase()))
                  .map((collection) => {
                    const folders = collection.folders ?? [];
                    const rootRequests = collection.requests
                      .filter((request) => !request.folderId)
                      .sort((a, b) => (a.order ?? 0) - (b.order ?? 0));
                    const rootFolders = folders
                      .filter((folder) => !folder.parentId)
                      .sort((a, b) => a.order - b.order);
                    return (
                      <Branch
                        key={collection.id}
                        label={collection.name}
                        icon={<Library size={16} />}
                        active={selectedContainer?.collectionId === collection.id && !selectedContainer.folderId}
                        expanded={openCollectionItems.has(`collection:${collection.id}`)}
                        onToggleExpanded={() => toggleCollectionItem(`collection:${collection.id}`)}
                        dropPosition={treeDropIndicator?.key === `collection:${collection.id}` ? "inside" : undefined}
                        actions={
                          <>
                            {collection.openApiSource?.url && (
                              <Menu.Item
                                onClick={() => startOpenApiSync(collection)}
                                leftSection={<Download size={16} />}
                              >
                                {text.syncOpenApi}
                              </Menu.Item>
                            )}
                            <Menu.Item
                              onClick={() => createFolder(collection.id)}
                              leftSection={<FolderPlus size={16} />}
                            >
                              {addFolderLabel}
                            </Menu.Item>
                            <Menu.Item
                              onClick={() => renameCollection(collection)}
                              leftSection={<Pencil size={16} />}
                            >
                              {renameCollectionLabel}
                            </Menu.Item>
                            <Menu.Item
                              onClick={() => exportCollection(collection)}
                              leftSection={<Download size={16} />}
                            >
                              {text.export}
                            </Menu.Item>
                            <Menu.Item
                              onClick={() => deleteCollection(collection)}
                              leftSection={<Trash2 size={16} />}
                            >
                              {text.deleteCollection}
                            </Menu.Item>
                          </>
                        }
                        onSelect={() => {
                          setSelectedCollectionId(collection.id);
                          setSelectedContainer({ collectionId: collection.id });
                        }}
                        onDragOver={(event) => handleSavedTreeDragOver(event, collection, { kind: "root" }, `collection:${collection.id}`)}
                        onDragLeave={(event) => {
                          if (!event.currentTarget.contains(event.relatedTarget as Node | null)) setTreeDropIndicator(null);
                        }}
                        onDrop={(event) => handleTreeDrop(event, collection, { kind: "root" })}
                      >
                        {rootRequests.map((request) => renderSavedRequest(collection, request))}
                        {rootFolders.map((folder) => renderFolder(collection, folder))}
                      </Branch>
                    );
                  })}
              </Stack>
            </BranchList>
            {!collections.length && <p className="px-2 py-4 text-xs ">{text.emptyCollections}</p>}
          </div>
        ) : (
          <div className="min-h-0 flex-1 overflow-y-auto p-2">
            {history.map((entry) => (
              <Button
                key={entry.id}
                variant="subtle"
                className="mb-1 flex w-full items-start justify-start gap-2"
                onClick={() => openHistory(entry)}
              >
                <span className="w-12 shrink-0 font-mono text-[10px] font-bold">{entry.request.method}</span>
                <span className="min-w-0 flex-1 text-left">
                  <span className="block truncate text-xs">{entry.request.url}</span>
                  <span className="mt-1 block text-[10px]">
                    {entry.response.status} · {new Date(entry.createdAt).toLocaleString(locale)}
                  </span>
                </span>
              </Button>
            ))}
            {!history.length && <p className="px-2 py-4 text-xs">{text.emptyHistory}</p>}
          </div>
        )}
      </Card>
      <div
        role="separator"
        aria-orientation="vertical"
        aria-label={text.collections}
        aria-valuenow={sidebarWidth}
        tabIndex={0}
        className="hidden w-2 shrink-0 cursor-col-resize touch-none items-center justify-center md:flex"
        onPointerDown={(event: PointerEvent<HTMLDivElement>) =>
          event.currentTarget.setPointerCapture(event.pointerId)
        }
        onPointerMove={(event: PointerEvent<HTMLDivElement>) => {
          if (!(event.buttons & 1)) return;
          const bounds = event.currentTarget.parentElement?.getBoundingClientRect();
          if (!bounds) return;
          setSidebarWidth(Math.min(Math.max(event.clientX - bounds.left, 240), bounds.width * 0.6));
        }}
        onKeyDown={(event) => {
          if (event.key === "ArrowLeft") setSidebarWidth((width) => Math.max(240, width - 16));
          if (event.key === "ArrowRight") setSidebarWidth((width) => width + 16);
        }}
      >
        <GripVertical size={16} />
      </div>
      <Stack ref={workspaceRef} miw={0} flex={1} gap="xs" className="overflow-hidden">
        <Card withBorder p="xs" className="flex flex-row! flex-wrap items-center gap-2 shrink-0">
          <ActionIcon
            size="xs"
            variant="subtle"
            hiddenFrom="md"
            aria-label={text.collections}
            title={text.collections}
            onClick={() => setMobileSidebarOpen(true)}
          >
            <PanelLeft size={16} />
          </ActionIcon>
          <Group ref={tabStrip} gap={4} wrap="nowrap" className="min-w-32 flex-1 overflow-x-auto">
            <Tabs
              miw="max-content"
              value={activeTab?.id ?? null}
              onChange={(value) => {
                if (!value) return;
                setSelectedContainer(null);
                setActiveTabId(value as string);
              }}
            >
              <Tabs.List className="flex-nowrap!">
                {tabs.map((tab) => {
                  const label = tab.request.name || text.requestTab;
                  return (
                    <Tabs.Tab key={tab.id} value={tab.id} title={label}>
                      <span className="inline-flex max-w-44 items-center gap-1">
                        <Text component="span" size="sm" truncate maw={150}>
                          {label}
                        </Text>
                        <ActionIcon
                          component="span"
                          variant="subtle"
                          size="xs"
                          role="button"
                          tabIndex={0}
                          aria-label={`${text.close}: ${label}`}
                          title={text.close}
                          onClick={(event) => {
                            event.stopPropagation();
                            closeTab(tab.id);
                          }}
                          onKeyDown={(event) => {
                            if (event.key === "Enter" || event.key === " ") {
                              event.preventDefault();
                              event.stopPropagation();
                              closeTab(tab.id);
                            }
                          }}
                        >
                          <X size={12} />
                        </ActionIcon>
                      </span>
                    </Tabs.Tab>
                  );
                })}
              </Tabs.List>
            </Tabs>
            <ActionIcon
              size="xs"
              variant="subtle"
              className="shrink-0"
              aria-label={text.newRequest}
              title={text.newRequest}
              onClick={() => addTab()}
            >
              <Plus size={16} />
            </ActionIcon>
          </Group>
          <div className="ml-auto flex shrink-0 items-center gap-2">
            <Select
              allowDeselect={false}
              className="w-40 shrink-0"
              aria-label={environmentLabel}
              value={activeEnvironment?.id ?? null}
              onChange={(optionValue) => {
                if (optionValue) {
                  setActiveEnvironmentId(optionValue);
                  projectData.write("active-environment", optionValue);
                }
              }}
              data={environments.map((environment) => ({ value: environment.id, label: environment.name }))}
            />
            <ActionIcon
              size="sm"
              variant="subtle"
              aria-label={
                locale === "zh-CN" ? "环境设置" : locale === "zh-TW" ? "環境設定" : "Environment settings"
              }
              title={locale === "zh-CN" ? "环境设置" : locale === "zh-TW" ? "環境設定" : "Environment settings"}
              onClick={() => navigate("/http/environments")}
            >
              <Settings2 size={16} />
            </ActionIcon>
          </div>
        </Card>
        {selectedCollection ? (
          <CollectionSettingsPanel
            collection={selectedCollection}
            text={text}
            variables={variables}
            missingVariableLabel={missingVariableLabel}
            onChange={(settings) =>
              updateCollection(selectedCollection.id, (collection) => ({ ...collection, settings }))
            }
          />
        ) : !activeTab ? (
          <Card withBorder flex={1} className="items-center justify-center">
            <Stack align="center" gap="sm">
              <Send size={32} color="var(--mantine-color-dimmed)" />
              <Text size="sm" c="dimmed" ta="center">{text.noActiveRequest}</Text>
              <Button leftSection={<Plus size={16} />} onClick={() => addTab()}>
                {text.newRequest}
              </Button>
            </Stack>
          </Card>
        ) : (
          <Splitter
            flex={1}
            mih={0}
            miw={0}
            orientation={sideBySide ? "horizontal" : "vertical"}
            lineSize={12}
            getHandleProps={() => ({ "aria-label": `${text.requestTab} / ${text.response}` })}
          >
            <Splitter.Pane defaultSize={56} min={30} miw={0} mih={0}>
              <Card withBorder h="100%" className="min-h-0 min-w-0 overflow-y-auto!">
                <div className="pb-1">
                  <div className="mb-3 flex items-center gap-2">
                    <label htmlFor="request-name" className="shrink-0 text-xs font-medium ">
                      {requestNameLabel}
                    </label>
                    <TextInput
                      id="request-name"
                      className="min-w-0 flex-1"
                      value={draft.name}
                      onChange={(event) => updateDraft({ name: event.target.value })}
                    />
                    <ActionIcon
                      size="sm"
                      variant="subtle"
                      aria-label={text.copyCurl}
                      title={text.copyCurl}
                      onClick={() => void copyCurl()}
                    >
                      <Copy size={16} />
                    </ActionIcon>
                  </div>
                  <div className="mb-3 flex items-start gap-2">
                    <label htmlFor="request-description" className="mt-1.5 shrink-0 text-xs font-medium">
                      {text.requestDescription}
                    </label>
                    <Textarea
                      id="request-description"
                      className="min-w-0 flex-1"
                      autosize
                      minRows={1}
                      maxRows={4}
                      placeholder={text.requestDescriptionPlaceholder}
                      value={draft.description ?? ""}
                      onChange={(event) => updateDraft({ description: event.target.value })}
                    />
                  </div>
                  <div className="flex flex-wrap gap-2">
                    {!methods.includes(draft.method) && (
                      <TextInput
                        className="w-28 shrink-0"
                        aria-label={text.customMethod}
                        placeholder={text.customMethod}
                        value={draft.method}
                        onChange={(event) => updateDraft({ method: event.target.value })}
                      />
                    )}
                    <Select
                      allowDeselect={false}
                      className="w-full sm:w-32"
                      value={methods.includes(draft.method) ? draft.method : "CUSTOM"}
                      onChange={(optionValue) => {
                        if (optionValue === "CUSTOM") updateDraft({ method: "" });
                        else if (optionValue) updateDraft({ method: optionValue });
                      }}
                      data={[...methods, { value: "CUSTOM", label: text.customMethod }]}
                    />
                    <VariableInput
                      className="min-w-40 flex-1 font-mono"
                      variables={variables}
                      missingVariableLabel={missingVariableLabel}
                      placeholder={text.url}
                      value={draft.url}
                      onChange={(event) => updateDraft({ url: event.target.value })}
                      onBlur={syncUrlQuery}
                      onKeyDown={(event) => {
                        if (event.key === "Enter") {
                          syncUrlQuery();
                          void sendRequest();
                        }
                      }}
                    />
                    <Button
                      onClick={() => (busy ? requestControllerRef.current?.abort() : void sendRequest())}
                      leftSection={<Send size={16} />}
                      disabled={!busy && !draft.url.trim()}
                    >
                      {busy ? stopLabel : text.send}
                    </Button>
                    <Button variant="outline" onClick={saveRequest} leftSection={<Save size={16} />}>
                      {text.save}
                    </Button>
                  </div>
                  <Tabs
                    className="mt-4"
                    value={section}
                    onChange={(value) => value && setSection(value as typeof section)}
                  >
                    <Tabs.List>
                      {(
                        [
                          { id: "params", label: text.params },
                          { id: "headers", label: text.headers },
                          { id: "auth", label: text.auth },
                          { id: "body", label: text.body },
                        ] as const
                      ).map((item) => (
                        <Tabs.Tab key={item.id} value={item.id}>
                          {item.label}
                          {item.id === "params" && paramCount ? ` (${paramCount})` : ""}
                          {item.id === "headers" && draft.headers.filter((pair) => pair.enabled && pair.key).length
                            ? ` (${draft.headers.filter((pair) => pair.enabled && pair.key).length})`
                            : ""}
                        </Tabs.Tab>
                      ))}
                    </Tabs.List>
                  </Tabs>
                  <div className="min-h-44 pt-3">
                    {section === "params" && (
                      <div className="space-y-4">
                        <PairEditor
                          rows={draft.pathParams}
                          label={text.pathParams}
                          addLabel={text.addParam}
                          text={text}
                          variables={variables}
                          missingVariableLabel={missingVariableLabel}
                          keyReadOnly
                          allowAdd={false}
                          allowRemove={false}
                          emptyLabel={text.noPathParams}
                          onChange={(rows) => updateDraft({ pathParams: rows })}
                        />
                        <PairEditor
                          rows={draft.params}
                          label={text.query}
                          addLabel={text.addParam}
                          text={text}
                          variables={variables}
                          missingVariableLabel={missingVariableLabel}
                          onChange={(rows) => updateDraft({ params: rows })}
                        />
                      </div>
                    )}
                    {section === "headers" && (
                      <PairEditor
                        rows={draft.headers}
                        label={text.headers}
                        addLabel={text.addHeader}
                        text={text}
                        variables={variables}
                        missingVariableLabel={missingVariableLabel}
                        keySuggestions={commonHeaders}
                        valueSuggestionsByKey={commonHeaderValues}
                        onChange={(rows) => updateDraft({ headers: rows })}
                      />
                    )}
                    {section === "auth" && (
                      <div className="max-w-2xl space-y-3">
                        <label className="block text-xs font-medium">{text.auth}</label>
                        <Select
                          allowDeselect={false}
                          className="w-full max-w-sm"
                          value={draft.auth}
                          onChange={(optionValue) => {
                            if (optionValue) updateDraft({ auth: optionValue as RequestAuthType });
                          }}
                          data={[
                            { value: "inherit", label: text.inheritParent },
                            { value: "none", label: text.none },
                            { value: "bearer", label: text.bearer },
                            { value: "basic", label: text.basic },
                            { value: "api-key", label: text.apiKey },
                          ]}
                        />
                        {draft.auth === "inherit" && (
                          <Text size="xs" c="dimmed">
                            {text.inheritedAuthHint}
                          </Text>
                        )}
                        {draft.auth === "bearer" && (
                          <VariableInput
                            type="password"
                            className="min-w-0"
                            variables={variables}
                            missingVariableLabel={missingVariableLabel}
                            placeholder={text.token}
                            value={draft.authValue}
                            onChange={(event) => updateDraft({ authValue: event.target.value })}
                          />
                        )}
                        {draft.auth === "basic" && (
                          <div className="grid gap-2 sm:grid-cols-2">
                            <VariableInput
                              className="min-w-0"
                              variables={variables}
                              missingVariableLabel={missingVariableLabel}
                              placeholder={text.username}
                              value={draft.authValue}
                              onChange={(event) => updateDraft({ authValue: event.target.value })}
                            />
                            <VariableInput
                              type="password"
                              className="min-w-0"
                              variables={variables}
                              missingVariableLabel={missingVariableLabel}
                              placeholder={text.password}
                              value={draft.authPassword}
                              onChange={(event) => updateDraft({ authPassword: event.target.value })}
                            />
                          </div>
                        )}
                        {draft.auth === "api-key" && (
                          <div className="grid gap-2 sm:grid-cols-[1fr_1fr_auto]">
                            <VariableInput
                              className="min-w-0"
                              variables={variables}
                              missingVariableLabel={missingVariableLabel}
                              placeholder={text.key}
                              value={draft.apiKeyName}
                              onChange={(event) => updateDraft({ apiKeyName: event.target.value })}
                            />
                            <VariableInput
                              className="min-w-0"
                              variables={variables}
                              missingVariableLabel={missingVariableLabel}
                              placeholder={text.value}
                              value={draft.apiKeyValue}
                              onChange={(event) => updateDraft({ apiKeyValue: event.target.value })}
                            />
                            <Select
                              allowDeselect={false}
                              className="w-32 shrink-0"
                              value={draft.apiKeyLocation}
                              onChange={(optionValue) => {
                                if (optionValue === "header" || optionValue === "query")
                                  updateDraft({ apiKeyLocation: optionValue });
                              }}
                              data={[
                                { value: "header", label: text.headers },
                                { value: "query", label: text.params },
                              ]}
                            />
                          </div>
                        )}
                      </div>
                    )}
                    {section === "body" && (
                      <div className="space-y-2">
                        <Select
                          allowDeselect={false}
                          className="w-full max-w-sm"
                          value={draft.bodyMode}
                          onChange={(optionValue) => {
                            if (optionValue) updateDraft({ bodyMode: optionValue as Draft["bodyMode"] });
                          }}
                          data={[
                            { value: "none", label: text.none },
                            { value: "json", label: text.rawJson },
                            { value: "xml", label: text.rawXml },
                            { value: "text", label: text.rawText },
                            { value: "form-urlencoded", label: "x-www-form-urlencoded" },
                            "form-data",
                            { value: "binary", label: text.binary },
                          ]}
                        />
                        {draft.bodyMode === "none" ? (
                          <p className="py-8 text-center text-xs">{text.noBody}</p>
                        ) : draft.bodyMode === "binary" ? (
                          <div className="flex flex-wrap items-center gap-3 p-4">
                            <FileButton
                              inputProps={{
                                onClick: (event) => {
                                  event.currentTarget.value = "";
                                },
                              }}
                              onChange={(file) => selectBinaryFile(file ?? undefined)}
                            >
                              {(props) => (
                                <Button {...props} variant="outline">
                                  {text.chooseFile}
                                </Button>
                              )}
                            </FileButton>
                            <span className="break-all text-xs">{draft.bodyFileName || text.noFile}</span>
                          </div>
                        ) : draft.bodyMode === "form-urlencoded" || draft.bodyMode === "form-data" ? (
                          <PairEditor
                            rows={
                              draft.bodyMode === "form-data"
                                ? draft.formParams
                                : draft.formParams.filter((row) => row.fieldType !== "file")
                            }
                            label={draft.bodyMode === "form-data" ? "form-data" : "x-www-form-urlencoded"}
                            addLabel={text.addParam}
                            text={text}
                            variables={variables}
                            missingVariableLabel={missingVariableLabel}
                            files={draft.bodyMode === "form-data" ? formFiles : undefined}
                            onFilesChange={selectFormFiles}
                            onChange={(rows) =>
                              updateDraft({
                                formParams:
                                  draft.bodyMode === "form-data"
                                    ? rows
                                    : [...rows, ...draft.formParams.filter((row) => row.fieldType === "file")],
                              })
                            }
                          />
                        ) : (
                          <VariableTextarea
                            syntax={
                              draft.bodyMode === "json" || draft.bodyMode === "xml" ? draft.bodyMode : undefined
                            }
                            rows={12}
                            className="min-h-72 w-full max-w-4xl resize-y font-mono text-xs"
                            variables={variables}
                            missingVariableLabel={missingVariableLabel}
                            value={draft.body}
                            onChange={(event) => updateDraft({ body: event.target.value })}
                            placeholder={
                              draft.bodyMode === "json"
                                ? '{\n  "name": "example"\n}'
                                : draft.bodyMode === "xml"
                                  ? "<root>\n  <name>example</name>\n</root>"
                                  : ""
                            }
                          />
                        )}
                      </div>
                    )}
                  </div>
                </div>
              </Card>
            </Splitter.Pane>
            <Splitter.Pane defaultSize={44} min={30} miw={0} mih={0}>
              <Card withBorder h="100%" className="flex min-h-0 min-w-0 flex-col overflow-y-auto!">
                <div className="flex min-h-12 shrink-0 flex-wrap items-center justify-between gap-2">
                  <div className="flex items-center gap-3">
                    <h2 className="text-sm font-semibold">{text.response}</h2>
                    {response && (
                      <div className="flex items-center gap-2">
                        <Badge
                          variant={response.status >= 400 ? "filled" : "light"}
                          color={response.status >= 400 ? "red" : "teal"}
                        >
                          {response.status} {response.statusText}
                        </Badge>
                        <span className="text-xs">{response.durationMs} ms</span>
                        <span className="text-xs">{formatBytes(response.size)}</span>
                      </div>
                    )}
                  </div>
                  {response && (
                    <div className="flex items-center gap-2">
                      <Button
                        size="xs"
                        variant="subtle"
                        onClick={() => void copyResponse()}
                        leftSection={<Copy size={16} />}
                      >
                        {text.copy}
                      </Button>
                      <Button
                        size="xs"
                        variant="subtle"
                        onClick={() => setResponseMode((mode) => (mode === "pretty" ? "raw" : "pretty"))}
                      >
                        {responseMode === "pretty" ? text.raw : text.pretty}
                      </Button>
                    </div>
                  )}
                </div>
                {response ? (
                  <>
                    <Tabs
                      value={responseSection}
                      onChange={(value) => value && setResponseSection(value as typeof responseSection)}
                    >
                      <Tabs.List>
                        {(
                          [
                            { id: "body", label: text.responseBody },
                            { id: "headers", label: text.responseHeaders },
                          ] as const
                        ).map((item) => (
                          <Tabs.Tab key={item.id} value={item.id}>
                            {item.label}
                          </Tabs.Tab>
                        ))}
                      </Tabs.List>
                    </Tabs>
                    <div className="min-h-32 flex-1 overflow-auto pt-3">
                      {responseSection === "body" ? (
                        response.body ? (
                          <SyntaxCode
                            value={
                              responseMode === "pretty"
                                ? prettyBody(
                                    response.body,
                                    response.headers["Content-Type"] || response.headers["content-type"] || "",
                                  )
                                : response.body
                            }
                            contentType={response.headers["Content-Type"] || response.headers["content-type"] || ""}
                          />
                        ) : (
                          <p className="text-xs">{text.responseEmpty}</p>
                        )
                      ) : (
                        <Code block>{JSON.stringify(response.headers, null, 2)}</Code>
                      )}
                      {response.truncated && <p className="mt-4">{text.truncated}</p>}
                      {response.finalUrl && <p className="mt-4 break-all text-[10px]">{response.finalUrl}</p>}
                    </div>
                  </>
                ) : (
                  <Stack flex={1} align="center" justify="center" gap="xs" c="dimmed">
                    <Activity size={32} />
                    <Text size="sm" ta="center">
                      {text.noResponse}
                    </Text>
                  </Stack>
                )}
              </Card>
            </Splitter.Pane>
          </Splitter>
        )}
      </Stack>
      <PromptDialog
        open={Boolean(namePrompt)}
        onOpenChange={(open) => {
          if (!open) setNamePrompt(null);
        }}
        title={
          namePrompt?.mode === "collection"
            ? text.createCollectionPrompt
            : namePrompt?.mode === "folder"
              ? addFolderLabel
              : namePrompt?.mode === "rename-folder"
                ? renameFolderLabel
                : renameCollectionLabel
        }
        initialValue={namePrompt?.initialValue ?? ""}
        submitLabel={
          namePrompt?.mode === "rename-collection" || namePrompt?.mode === "rename-folder" ? text.save : text.add
        }
        onSubmit={submitName}
      />
      <ConfirmDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null);
        }}
        title={text.deleteCollection}
        description={text.confirmDelete}
        confirmLabel={text.deleteCollection}
        destructive
        onConfirm={confirmDeleteCollection}
      />
      <OpenApiImportDialog
        open={Boolean(openApiDialog)}
        initialCollectionId={openApiDialog?.collectionId ?? selectedCollectionId}
        initialFolderId={openApiDialog?.folderId}
        initialUrl={openApiDialog?.url}
        initialBasicAuth={openApiDialog?.basicAuth}
        collections={importTargets}
        locale={locale}
        onClose={() => setOpenApiDialog(null)}
        onApply={applyOpenApiImport}
      />
      <ConfirmDialog
        open={Boolean(deleteRequestTarget)}
        onOpenChange={(open) => {
          if (!open) setDeleteRequestTarget(null);
        }}
        title={text.remove}
        description={deleteRequestConfirmation}
        confirmLabel={text.remove}
        destructive
        onConfirm={confirmDeleteRequest}
      />
    </div>
  );
}

function OpenApiImportDialog({
  open,
  initialCollectionId,
  initialFolderId,
  initialUrl,
  initialBasicAuth,
  collections,
  locale,
  onClose,
  onApply,
}: {
  open: boolean;
  initialCollectionId?: string;
  initialFolderId?: string;
  initialUrl?: string;
  initialBasicAuth?: { username: string; password: string };
  collections: Collection[];
  locale: string;
  onClose: () => void;
  onApply: (collection: Collection, result: ImportResult, baseUrl?: string) => void;
}) {
  const text = labels[(locale in labels ? locale : "zh-CN") as keyof typeof labels];
  const [collectionId, setCollectionId] = useState(initialCollectionId ?? collections[0]?.id ?? "");
  const [folderId, setFolderId] = useState(initialFolderId ?? "");
  const [url, setUrl] = useState(initialUrl ?? "");
  const [basicAuthEnabled, setBasicAuthEnabled] = useState(Boolean(initialBasicAuth));
  const [basicUsername, setBasicUsername] = useState(initialBasicAuth?.username ?? "");
  const [basicPassword, setBasicPassword] = useState(initialBasicAuth?.password ?? "");
  const [file, setFile] = useState<File | null>(null);
  const [folderFiles, setFolderFiles] = useState<File[]>([]);
  const [preview, setPreview] = useState<ImportPreview | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const buildPreviewId = useRef(0);
  const collection = collections.find((item) => item.id === collectionId);
  useEffect(() => {
    buildPreviewId.current++;
    setLoading(false);
    if (!open) return;
    setCollectionId(initialCollectionId ?? collections[0]?.id ?? "");
    setFolderId(initialFolderId ?? "");
    setUrl(initialUrl ?? "");
    setFile(null);
    setFolderFiles([]);
    setPreview(null);
    setError("");
    setBasicAuthEnabled(Boolean(initialBasicAuth));
    setBasicUsername(initialBasicAuth?.username ?? "");
    setBasicPassword(initialBasicAuth?.password ?? "");
  }, [open, initialCollectionId, initialFolderId, initialUrl, initialBasicAuth, collections]);
  const folderOptions = useMemo(() => {
    const result: Array<{ id: string; path: string }> = [];
    const folders = collection?.folders ?? [];
    const visit = (parentId: string | undefined, parentPath = "") =>
      folders
        .filter((item) => item.parentId === parentId)
        .sort((a, b) => a.order - b.order)
        .forEach((folder) => {
          const path = parentPath ? `${parentPath} / ${folder.name}` : folder.name;
          result.push({ id: folder.id, path });
          visit(folder.id, path);
        });
    visit(undefined);
    return result;
  }, [collection]);
  function invalidatePreview() {
    buildPreviewId.current++;
    setLoading(false);
    setPreview(null);
    setError("");
  }
  async function buildPreview() {
    if (!collection) {
      setError(text.noCollections);
      return;
    }
    if (!file && !url.trim()) {
      setError(text.openApiInvalid);
      return;
    }
    const previewId = ++buildPreviewId.current;
    setLoading(true);
    setError("");
    setPreview(null);
    try {
      let source = "";
      let sourceUrl = "";
      if (file) source = await file.text();
      else {
        sourceUrl = url.trim();
        source = await fetchOpenApiDocument(sourceUrl, sourceUrl);
      }
      const documentBaseUrl = file
        ? folderFiles.length
          ? new URL(file.webkitRelativePath || file.name, "https://openapi.local/").href
          : ""
        : sourceUrl;
      const referenceDocuments: Record<string, string> = {};
      let document: unknown;
      for (let attempts = 0; attempts <= 64; attempts++) {
        const parsed = await api<OpenAPIParseResult>("/api/http/openapi/parse", {
          method: "POST",
          body: JSON.stringify({ sourceDocument: source, documentBaseUrl, referenceDocuments }),
        });
        if (parsed.document) {
          document = parsed.document;
          break;
        }
        const missing = parsed.missingReferences ?? [];
        if (!missing.length) throw new Error(text.openApiInvalid);
        await Promise.all(missing.map(async (referenceUrl) => {
          const parsedReference = new URL(referenceUrl);
          if (file && folderFiles.length && parsedReference.origin === "https://openapi.local") {
            const relativePath = decodeURIComponent(parsedReference.pathname.slice(1));
            const referencedFile = folderFiles.find(
              (item) => (item.webkitRelativePath || item.name).replace(/\\/g, "/") === relativePath,
            );
            if (!referencedFile)
              throw new Error(`Referenced file was not included in the selected folder: ${relativePath}`);
            referenceDocuments[referenceUrl] = await referencedFile.text();
            return;
          }
          referenceDocuments[referenceUrl] = await fetchOpenApiDocument(referenceUrl, sourceUrl);
        }));
        if (attempts === 64) throw new Error("Too many external OpenAPI documents");
      }
      const auth =
        sourceUrl && basicAuthEnabled ? { username: basicUsername, password: basicPassword } : undefined;
      const diff = await api<ImportSummary>("/api/http/openapi/import", {
        method: "POST",
        body: JSON.stringify({ ...importSnapshot(collection, folderId, sourceUrl, document), preview: true }),
      });
      if (previewId !== buildPreviewId.current || !open) return;
      setPreview({
        document,
        total: diff.total,
        sourceUrl,
        auth,
        added: diff.added,
        updated: diff.updated,
        removed: diff.removed,
        changes: diff.changes,
      });
    } catch (reason) {
      if (previewId === buildPreviewId.current && open)
        setError(reason instanceof Error ? reason.message : text.openApiInvalid);
    } finally {
      if (previewId === buildPreviewId.current) setLoading(false);
    }
  }
  async function fetchOpenApiDocument(documentUrl: string, mainSourceUrl: string) {
    const headers: Record<string, string> = {
      Accept: "application/json, application/yaml, text/yaml, text/plain",
    };
    const parsedDocumentUrl = new URL(documentUrl);
    if (parsedDocumentUrl.protocol !== "http:" && parsedDocumentUrl.protocol !== "https:")
      throw new Error(text.openApiInvalid);
    const sameOriginAsSource = Boolean(
      mainSourceUrl && parsedDocumentUrl.origin === new URL(mainSourceUrl).origin,
    );
    if (basicAuthEnabled && sameOriginAsSource)
      headers.Authorization = `Basic ${btoa(unescape(encodeURIComponent(`${basicUsername}:${basicPassword}`)))}`;
    const response = await fetch(parsedDocumentUrl.href, { headers, cache: "no-store" }).catch(() => {
      throw new Error(text.openApiFetchFailed);
    });
    if (!response.ok) throw new Error(`${response.status} ${response.statusText}`);
    return response.text();
  }

  async function applyPreview() {
    if (!collection || !preview || loading) return;
    const current = ++buildPreviewId.current;
    setLoading(true);
    setError("");
    try {
      const result = await api<ImportResult>("/api/http/openapi/import", {
        method: "POST",
        body: JSON.stringify(importSnapshot(collection, folderId, preview.sourceUrl, preview.document)),
      });
      if (current !== buildPreviewId.current) return;
      onApply(applyImportResult(collection, folderId, preview, result), result, result.baseUrl ?? preview.baseUrl);
    } catch (reason) {
      if (current === buildPreviewId.current)
        setError(reason instanceof Error ? reason.message : text.openApiInvalid);
    } finally {
      if (current === buildPreviewId.current) setLoading(false);
    }
  }
  return (
    <Modal opened={open} onClose={onClose} size="lg" title={initialUrl ? text.syncOpenApi : text.importOpenApi}>
      <Stack>
        <Input.Wrapper label={text.openApiCollection}>
          <Select
            allowDeselect={false}
            className="w-full"
            disabled={loading}
            value={collectionId || null}
            onChange={(optionValue) => {
              if (optionValue) {
                setCollectionId(optionValue);
                setFolderId("");
                invalidatePreview();
              }
            }}
            data={collections.map((item) => ({ value: item.id, label: item.name }))}
          />
        </Input.Wrapper>
        <Input.Wrapper label={text.openApiFolder}>
          <Select
            allowDeselect={false}
            className="w-full"
            disabled={loading}
            value={folderId || "root"}
            onChange={(optionValue) => {
              setFolderId(optionValue === "root" ? "" : (optionValue ?? ""));
              invalidatePreview();
            }}
            data={[
              { value: "root", label: text.rootFolder },
              ...folderOptions.map((item) => ({ value: item.id, label: item.path })),
            ]}
          />
        </Input.Wrapper>
        <Input.Wrapper label={text.openApiUrl}>
          <TextInput
            className="w-full"
            value={url}
            disabled={Boolean(file) || loading}
            onChange={(event) => {
              setUrl(event.target.value);
              invalidatePreview();
            }}
            placeholder="https://example.com/openapi.yaml"
          />
        </Input.Wrapper>
        {!file && (
          <div className="space-y-2">
            <Checkbox
              disabled={loading}
              checked={basicAuthEnabled}
              onChange={(event) => {
                setBasicAuthEnabled(event.currentTarget.checked);
                invalidatePreview();
              }}
              label={text.basicAuth}
            />
            {basicAuthEnabled && (
              <div className="grid gap-2 sm:grid-cols-2">
                <TextInput
                  className="w-full"
                  disabled={loading}
                  autoComplete="username"
                  placeholder={text.username}
                  value={basicUsername}
                  onChange={(event) => {
                    setBasicUsername(event.target.value);
                    invalidatePreview();
                  }}
                />
                <TextInput
                  className="w-full"
                  disabled={loading}
                  type="password"
                  autoComplete="current-password"
                  placeholder={text.password}
                  value={basicPassword}
                  onChange={(event) => {
                    setBasicPassword(event.target.value);
                    invalidatePreview();
                  }}
                />
              </div>
            )}
          </div>
        )}
        <div className="flex flex-wrap items-center gap-2">
          <FileButton
            inputProps={{
              onClick: (event) => {
                event.currentTarget.value = "";
              },
            }}
            accept=".json,.yaml,.yml,application/json,application/yaml,text/yaml"
            disabled={loading}
            onChange={(selected) => {
              if (!selected) return;
              setFile(selected);
              setFolderFiles([]);
              invalidatePreview();
              setUrl("");
            }}
          >
            {(props) => (
              <Button {...props} disabled={loading} variant="default" leftSection={<FilePlus2 size={16} />}>
                {folderFiles.length && file
                  ? file.webkitRelativePath || file.name
                  : (file?.name ?? text.chooseOpenApiFile)}
              </Button>
            )}
          </FileButton>
          <FileButton
            inputProps={{
              onClick: (event) => {
                event.currentTarget.value = "";
              },
            }}
            multiple
            disabled={loading}
            ref={(node) => {
              node?.setAttribute("webkitdirectory", "");
            }}
            onChange={(selectedFiles) => {
              const documents = selectedFiles.filter((item) => /\.(json|ya?ml)$/i.test(item.name));
              const preferred = [...documents].sort((left, right) => {
                const rank = (item: File) =>
                  /(^|\/)(openapi|swagger|api)\.(json|ya?ml)$/i.test(item.webkitRelativePath || item.name) ? 0 : 1;
                return (
                  rank(left) - rank(right) ||
                  (left.webkitRelativePath || left.name).localeCompare(right.webkitRelativePath || right.name)
                );
              });
              setFolderFiles(selectedFiles);
              setFile(preferred[0] ?? null);
              invalidatePreview();
              if (selectedFiles.length) setUrl("");
            }}
          >
            {(props) => (
              <Button {...props} variant="subtle" size="xs" disabled={loading}>
                {locale === "zh-CN"
                  ? "选择 OpenAPI 文件夹"
                  : locale === "zh-TW"
                    ? "選擇 OpenAPI 資料夾"
                    : "Choose OpenAPI folder"}
              </Button>
            )}
          </FileButton>
          {folderFiles.length > 0 && (
            <Select
              allowDeselect={false}
              className="w-full"
              disabled={loading}
              value={file ? file.webkitRelativePath || file.name : null}
              onChange={(optionValue) => {
                const next = folderFiles.find((item) => (item.webkitRelativePath || item.name) === optionValue);
                if (next) {
                  setFile(next);
                  invalidatePreview();
                }
              }}
              data={folderFiles
                .filter((item) => /\.(json|ya?ml)$/i.test(item.name))
                .map((item) => item.webkitRelativePath || item.name)}
            />
          )}
          {file && (
            <Button
              variant="subtle"
              size="xs"
              disabled={loading}
              onClick={() => {
                setFile(null);
                setFolderFiles([]);
                invalidatePreview();
              }}
            >
              {text.remove}
            </Button>
          )}
        </div>
        {preview && (
          <div className="max-h-52 space-y-2 overflow-y-auto p-3 text-sm">
            <p className="font-medium">
              {text.openApiPreview}: {preview.total} · {text.openApiAdded} {preview.added} · {text.openApiUpdated}{" "}
              {preview.updated} · {text.openApiRemoved} {preview.removed}
            </p>
            {(["added", "updated", "removed"] as const).map(
              (kind) =>
                preview.changes[kind].length > 0 && (
                  <div key={kind}>
                    <p className="text-xs font-semibold">
                      {kind === "added"
                        ? text.openApiAdded
                        : kind === "updated"
                          ? text.openApiUpdated
                          : text.openApiRemoved}
                    </p>
                    <ul className="list-inside list-disc">
                      {preview.changes[kind].map((name, index) => (
                        <li key={`${kind}-${index}`} className="truncate">
                          {name}
                        </li>
                      ))}
                    </ul>
                  </div>
                ),
            )}
          </div>
        )}
        {error && <Input.Error>{error}</Input.Error>}

        <Group justify="end">
          <Button variant="default" onClick={onClose}>
            {text.cancel}
          </Button>
          {preview ? (
            <Button variant="filled" loading={loading} onClick={() => void applyPreview()}>
              {text.openApiApply}
            </Button>
          ) : (
            <Button variant="filled" disabled={loading || !collection} onClick={() => void buildPreview()}>
              {loading ? text.openApiLoading : text.openApiPreview}
            </Button>
          )}
        </Group>
      </Stack>
    </Modal>
  );
}

export function EnvironmentSettingsPage() {
  return (
    <ProjectLayout>
      {(projectId) => <EnvironmentSettingsWorkspace key={projectId} />}
    </ProjectLayout>
  );
}

function EnvironmentSettingsWorkspace() {
  const { locale } = usePreferences();
  const projectData = useProjectData();
  const title = locale === "zh-CN" ? "环境配置" : locale === "zh-TW" ? "環境設定" : "Environment settings";
  const variablesLabel =
    locale === "zh-CN" ? "环境变量" : locale === "zh-TW" ? "環境變數" : "Environment variables";
  const addLabel = locale === "zh-CN" ? "新建环境" : locale === "zh-TW" ? "新增環境" : "New environment";
  const deleteLabel = locale === "zh-CN" ? "删除环境" : locale === "zh-TW" ? "刪除環境" : "Delete environment";
  const importLabel = locale === "zh-CN" ? "导入环境" : locale === "zh-TW" ? "匯入環境" : "Import environment";
  const exportLabel = locale === "zh-CN" ? "导出环境" : locale === "zh-TW" ? "匯出環境" : "Export environment";
  const nameLabel = locale === "zh-CN" ? "环境名称" : locale === "zh-TW" ? "環境名稱" : "Environment name";
  const sendLocationLabel =
    locale === "zh-CN" ? "请求发送位置" : locale === "zh-TW" ? "請求傳送位置" : "Send requests from";
  const browserLabel = locale === "zh-CN" ? "浏览器" : locale === "zh-TW" ? "瀏覽器" : "Browser";
  const serverLabel = locale === "zh-CN" ? "服务端" : locale === "zh-TW" ? "伺服器" : "Server";
  const [environments, setEnvironments] = useState<Environment[]>(() =>
    projectData.read<Environment[]>("environments", []),
  );
  const [activeId, setActiveId] = useState(() => projectData.read("active-environment", ""));
  const [namePromptOpen, setNamePromptOpen] = useState(false);
  const [deleteTarget, setDeleteTarget] = useState<Environment | null>(null);
  const active = environments.find((environment) => environment.id === activeId) ?? environments[0];
  const [activeName, setActiveName] = useState(active?.name ?? "");
  const duplicateNameMessage =
    locale === "zh-CN" ? "环境名称已存在" : locale === "zh-TW" ? "環境名稱已存在" : "Environment name already exists";

  useEffect(() => {
    setActiveName(active?.name ?? "");
  }, [active?.id, active?.name]);

  useEffect(() => {
    if (!environments.length) {
      const environment: Environment = { id: makeId(), name: "Development", variables: [], sendLocation: "server" };
      setEnvironments([environment]);
      setActiveId(environment.id);
      projectData.write("environments", [environment]);
      projectData.write("active-environment", environment.id);
      return;
    }
    if (!environments.some((environment) => environment.id === activeId)) {
      setActiveId(environments[0].id);
      projectData.write("active-environment", environments[0].id);
    }
  }, [environments, activeId, projectData.write]);

  function persist(next: Environment[]) {
    setEnvironments(next);
    projectData.write("environments", next);
  }
  function updateActive(update: Partial<Environment>) {
    if (!active) return;
    persist(
      environments.map((environment) =>
        environment.id === active.id ? { ...environment, ...update } : environment,
      ),
    );
  }
  function hasEnvironmentName(name: string, exceptId?: string) {
    const normalized = name.trim().toLowerCase();
    return environments.some(
      (environment) => environment.id !== exceptId && environment.name.trim().toLowerCase() === normalized,
    );
  }
  function saveActiveName() {
    if (!active) return;
    const name = activeName.trim();
    if (!name) {
      toast.error(locale === "zh-CN" ? "请输入环境名称" : locale === "zh-TW" ? "請輸入環境名稱" : "Enter an environment name");
      setActiveName(active.name);
      return;
    }
    if (hasEnvironmentName(name, active.id)) {
      toast.error(duplicateNameMessage);
      setActiveName(active.name);
      return;
    }
    setActiveName(name);
    if (name !== active.name) updateActive({ name });
  }
  function addEnvironment(name: string) {
    if (!name.trim()) return;
    if (hasEnvironmentName(name)) {
      toast.error(duplicateNameMessage);
      return;
    }
    const environment: Environment = { id: makeId(), name: name.trim(), variables: [], sendLocation: "server" };
    persist([...environments, environment]);
    setActiveId(environment.id);
    projectData.write("active-environment", environment.id);
    setNamePromptOpen(false);
  }
  function confirmDelete() {
    if (!deleteTarget) return;
    let next = environments.filter((environment) => environment.id !== deleteTarget.id);
    if (!next.length) next = [{ id: makeId(), name: "Development", variables: [], sendLocation: "server" }];
    persist(next);
    if (active?.id === deleteTarget.id) {
      setActiveId(next[0].id);
      projectData.write("active-environment", next[0].id);
    }
    setDeleteTarget(null);
  }
  function exportActive() {
    if (!active) return;
    const data = {
      name: active.name,
      sendLocation: active.sendLocation ?? "server",
      values: active.variables.map((variable) => ({
        key: variable.key,
        value: variable.value,
        enabled: variable.enabled,
        type: "default",
      })),
      _postman_variable_scope: "environment",
      _postman_exported_at: new Date().toISOString(),
      _postman_exported_using: "ReqMocker",
    };
    const href = URL.createObjectURL(new Blob([JSON.stringify(data, null, 2)], { type: "application/json" }));
    const anchor = document.createElement("a");
    anchor.href = href;
    anchor.download = `${active.name.replace(/[^\w-]+/g, "-")}.postman_environment.json`;
    anchor.click();
    URL.revokeObjectURL(href);
  }
  function importEnvironment(file?: File) {
    if (!file) return;
    void file
      .text()
      .then((raw) => {
        const data = JSON.parse(raw) as {
          name?: string;
          sendLocation?: "browser" | "server";
          values?: Array<{ key?: string; value?: string; enabled?: boolean; description?: string }>;
        };
        if (!Array.isArray(data.values)) throw new Error("Invalid environment file");
        const environment: Environment = {
          id: makeId(),
          name: (data.name || file.name.replace(/\.json$/i, "")).trim(),
          sendLocation: data.sendLocation === "browser" ? "browser" : "server",
          variables: data.values.map((item) => ({
            ...emptyPair(),
            key: item.key || "",
            value: item.value || "",
            description: item.description || "",
            enabled: item.enabled !== false,
          })),
        };
        if (hasEnvironmentName(environment.name)) {
          toast.error(duplicateNameMessage);
          return;
        }
        const next = [...environments, environment];
        persist(next);
        setActiveId(environment.id);
        projectData.write("active-environment", environment.id);
      })
      .catch(() =>
        toast.error(
          locale === "zh-CN"
            ? "无法读取环境文件"
            : locale === "zh-TW"
              ? "無法讀取環境檔案"
              : "Could not read environment file",
        ),
      );
  }

  return (
    <div className="grid min-h-0 flex-1 grid-cols-1 grid-rows-[minmax(9rem,30%)_minmax(0,1fr)] gap-3 p-3 xl:grid-cols-[18rem_minmax(0,1fr)] xl:grid-rows-1">
      <Card withBorder className="flex min-h-0 flex-col overflow-hidden p-0">
        <div className="flex h-12 shrink-0 items-center justify-between px-3">
          <h1 className="text-sm font-semibold">{title}</h1>
          <ActionIcon
            size="sm"
            variant="subtle"
            aria-label={addLabel}
            title={addLabel}
            onClick={() => setNamePromptOpen(true)}
          >
            <Plus size={16} />
          </ActionIcon>
        </div>
        <List
          aria-label={title}
          listStyleType="none"
          spacing={4}
          p="xs"
          className="min-h-0 flex-1 overflow-y-auto"
          styles={{ itemWrapper: { display: "block" }, itemLabel: { display: "block" } }}
        >
          {environments.map((environment) => {
            const selected = environment.id === active?.id;
            return (
              <List.Item key={environment.id}>
                <NavLink
                  component="button"
                  active={selected}
                  aria-current={selected ? "true" : undefined}
                  leftSection={<Globe size={16} />}
                  rightSection={selected ? <Check size={16} /> : null}
                  label={<Text component="span" display="block" size="sm" truncate>{environment.name || nameLabel}</Text>}
                  title={environment.name}
                  onClick={() => {
                    setActiveId(environment.id);
                    projectData.write("active-environment", environment.id);
                  }}
                />
              </List.Item>
            );
          })}
        </List>
        <div className="p-2">
          <FileButton
            inputProps={{
              onClick: (event) => {
                event.currentTarget.value = "";
              },
            }}
            accept="application/json,.json"
            onChange={(file) => importEnvironment(file ?? undefined)}
          >
            {(props) => (
              <Button {...props} variant="subtle" leftSection={<FilePlus2 size={16} />}>
                {importLabel}
              </Button>
            )}
          </FileButton>
        </div>
      </Card>
      <Card withBorder className="min-h-0 min-w-0 overflow-y-auto!">
        <div className="mx-auto w-full max-w-5xl">
          {active ? (
            <div className="space-y-6">
              <div className="flex flex-wrap items-end justify-between gap-3 pb-4">
                <label className="min-w-60 flex-1 space-y-2 max-w-lg">
                  <span className="text-xs font-medium">{nameLabel}</span>
                  <TextInput
                    value={activeName}
                    onChange={(event) => setActiveName(event.target.value)}
                    onBlur={saveActiveName}
                    onKeyDown={(event) => {
                      if (event.key === "Enter") event.currentTarget.blur();
                    }}
                  />
                </label>
                <Group gap="xs">
                  <Button variant="outline" onClick={exportActive} leftSection={<Download size={16} />}>
                    {exportLabel}
                  </Button>
                  <Button variant="light" color="red" onClick={() => setDeleteTarget(active)} leftSection={<Trash2 size={16} />}>
                    {deleteLabel}
                  </Button>
                </Group>
              </div>
              <Input.Wrapper label={sendLocationLabel}>
                <Select
                  allowDeselect={false}
                  className="w-full max-w-sm"
                  value={active.sendLocation ?? "server"}
                  onChange={(optionValue) => {
                    if (optionValue === "browser" || optionValue === "server")
                      updateActive({ sendLocation: optionValue });
                  }}
                  data={[
                    { value: "browser", label: browserLabel },
                    { value: "server", label: serverLabel },
                  ]}
                />
              </Input.Wrapper>
              <PairEditor
                rows={active.variables}
                label={variablesLabel}
                addLabel={locale === "zh-CN" ? "添加变量" : locale === "zh-TW" ? "新增變數" : "Add variable"}
                text={labels[locale]}
                onChange={(variables) => updateActive({ variables })}
              />
            </div>
          ) : (
            <div className="flex h-full items-center justify-center text-sm">{title}</div>
          )}
        </div>
      </Card>
      <PromptDialog
        open={namePromptOpen}
        onOpenChange={setNamePromptOpen}
        title={addLabel}
        submitLabel={locale === "zh-CN" ? "创建" : locale === "zh-TW" ? "建立" : "Create"}
        onSubmit={addEnvironment}
      />
      <ConfirmDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null);
        }}
        title={deleteLabel}
        description={
          locale === "zh-CN"
            ? `确定删除“${deleteTarget?.name ?? ""}”环境吗？`
            : locale === "zh-TW"
              ? `確定刪除「${deleteTarget?.name ?? ""}」環境嗎？`
              : `Delete the “${deleteTarget?.name ?? ""}” environment?`
        }
        confirmLabel={locale === "zh-CN" ? "删除" : locale === "zh-TW" ? "刪除" : "Delete"}
        destructive
        onConfirm={confirmDelete}
      />
    </div>
  );
}

function PairEditor({
  rows,
  label,
  addLabel,
  text,
  keySuggestions,
  valueSuggestionsByKey,
  variables,
  missingVariableLabel,
  files,
  onFilesChange,
  keyReadOnly = false,
  allowAdd = true,
  allowRemove = true,
  emptyLabel,
  onChange,
}: {
  rows: Pair[];
  label: string;
  addLabel: string;
  text: Labels;
  keySuggestions?: string[];
  valueSuggestionsByKey?: Record<string, string[]>;
  variables?: Record<string, string>;
  missingVariableLabel?: string;
  files?: Record<string, File[]>;
  onFilesChange?: (pairId: string, files: File[]) => void;
  keyReadOnly?: boolean;
  allowAdd?: boolean;
  allowRemove?: boolean;
  emptyLabel?: string;
  onChange: (rows: Pair[]) => void;
}) {
  const typed = Boolean(onFilesChange);
  const columns = typed
    ? "grid min-w-[480px] grid-cols-[20px_minmax(5rem,1fr)_6.5rem_minmax(7rem,1.4fr)_minmax(5rem,1fr)_24px] gap-2 px-2"
    : "grid min-w-[460px] grid-cols-[32px_minmax(6rem,1fr)_minmax(6rem,1fr)_minmax(6rem,1fr)_36px] gap-2 px-2";
  const types = [
    { value: "string", label: text.stringType },
    { value: "integer", label: text.integerType },
    { value: "number", label: text.numberType },
    { value: "boolean", label: text.booleanType },
    ...(files ? [{ value: "file", label: text.fileType }] : []),
  ];
  const update = (id: string, patch: Partial<Pair>) =>
    onChange(rows.map((row) => (row.id === id ? { ...row, ...patch } : row)));
  return (
    <div>
      <Group mb="xs" justify="space-between" gap="xs">
        <Text size="sm" fw={500}>
          {label}
        </Text>
        {allowAdd && (
          <Group gap="xs">
            {files && (
              <Button
                type="button"
                size="xs"
                variant="subtle"
                leftSection={<FilePlus2 size={16} />}
                onClick={() =>
                  onChange([...rows, { ...emptyPair(), fieldType: "file", multiple: true, required: true }])
                }
              >
                {text.addFile}
              </Button>
            )}
            <Button
              type="button"
              size="xs"
              variant="subtle"
              leftSection={<Plus size={16} />}
              onClick={() => onChange([...rows, emptyPair()])}
            >
              {addLabel}
            </Button>
          </Group>
        )}
      </Group>
      <Card withBorder className="overflow-x-auto">
        <div className={`${columns} py-2 text-xs font-medium`}>
          <span />
          <span>{text.key}</span>
          {typed && <span>{text.paramType}</span>}
          <span>{text.value}</span>
          <span>{text.description}</span>
          <span />
        </div>
        {rows.map((row) => {
          const valueSuggestions = valueSuggestionsByKey?.[row.key.trim().toLowerCase()];
          return (
            <div key={row.id} className={`${columns} items-center py-1`}>
              <Checkbox
                checked={row.enabled}
                onChange={(event) => update(row.id, { enabled: event.currentTarget.checked })}
                aria-label={text.add}
              />
              {keyReadOnly ? (
                <TextInput
                  aria-label={text.key}
                  title={row.key}
                  value={row.key}
                  readOnly
                  variant="filled"
                />
              ) : keySuggestions ? (
                <AutocompleteInput
                  value={row.key}
                  suggestions={keySuggestions}
                  aria-label={text.key}
                  placeholder={text.key}
                  variables={variables}
                  missingVariableLabel={missingVariableLabel}
                  onChange={(key) => update(row.id, { key })}
                />
              ) : (
                <VariableInput
                  variables={variables ?? {}}
                  missingVariableLabel={missingVariableLabel ?? "Not set in the current environment"}
                  placeholder={text.key}
                  value={row.key}
                  onChange={(event) => update(row.id, { key: event.target.value })}
                />
              )}
              {typed && (
                <Select
                  aria-label={text.paramType}
                  data={types}
                  value={formType(row)}
                  allowDeselect={false}
                  onChange={(value) => {
                    if (!value || value === formType(row)) return;
                    const file = value === "file";
                    const wasFile = row.fieldType === "file";
                    if (wasFile) onFilesChange?.(row.id, []);
                    update(row.id, {
                      fieldType: file ? "file" : "text",
                      valueType: file ? "string" : value,
                      value: file || wasFile ? "" : row.value,
                      multiple: file,
                      required: file ? true : wasFile ? undefined : row.required,
                      fileName: undefined,
                      fileContentType: undefined,
                    });
                  }}
                />
              )}
              {row.fieldType === "file" ? (
                <div className="flex min-w-0 items-center gap-1">
                  <FileButton
                    inputProps={{
                      onClick: (event) => {
                        event.currentTarget.value = "";
                      },
                    }}
                    multiple={row.multiple}
                    onChange={(value) => {
                      const selected: File[] = Array.isArray(value) ? value : value ? [value] : [];
                      onFilesChange?.(row.id, selected);
                      update(row.id, {
                        fileName: selected.map((file) => file.name).join(", "),
                        fileContentType: selected[0]?.type ?? "",
                      });
                    }}
                  >
                    {(props) => (
                      <Button
                        {...props}
                        variant="outline"
                        size="xs"
                        miw={0}
                        title={row.fileName || text.chooseFile}
                      >
                        {files?.[row.id]?.map((file) => file.name).join(", ") || text.chooseFile}
                      </Button>
                    )}
                  </FileButton>
                  {files?.[row.id]?.length ? (
                    <ActionIcon
                      variant="subtle"
                      size="xs"
                      aria-label={text.remove}
                      onClick={() => {
                        onFilesChange?.(row.id, []);
                        update(row.id, { fileName: "", fileContentType: "" });
                      }}
                    >
                      <X size={16} />
                    </ActionIcon>
                  ) : null}
                </div>
              ) : typed && formType(row) === "boolean" ? (
                <Autocomplete
                  data={["true", "false"]}
                  value={row.value}
                  placeholder={text.value}
                  aria-label={text.value}
                  error={!validFormValue(row, variables ?? {})}
                  onChange={(value) => update(row.id, { value })}
                />
              ) : valueSuggestions ? (
                <AutocompleteInput
                  value={row.value}
                  suggestions={valueSuggestions}
                  aria-label={text.value}
                  placeholder={text.value}
                  variables={variables}
                  missingVariableLabel={missingVariableLabel}
                  onChange={(value) => update(row.id, { value })}
                />
              ) : (
                <VariableInput
                  variables={variables ?? {}}
                  missingVariableLabel={missingVariableLabel ?? "Not set in the current environment"}
                  placeholder={text.value}
                  error={typed && !validFormValue(row, variables ?? {})}
                  inputMode={
                    typed && formType(row) === "integer"
                      ? "numeric"
                      : typed && formType(row) === "number"
                        ? "decimal"
                        : undefined
                  }
                  value={row.value}
                  onChange={(event) => update(row.id, { value: event.target.value })}
                />
              )}
              <TextInput
                placeholder={text.description}
                value={row.description}
                onChange={(event) => update(row.id, { description: event.target.value })}
              />
              {allowRemove ? (
                <ActionIcon
                  size="xs"
                  variant="subtle"
                  aria-label={text.remove}
                  onClick={() => {
                    onFilesChange?.(row.id, []);
                    onChange(rows.filter((item) => item.id !== row.id));
                  }}
                >
                  <X size={16} />
                </ActionIcon>
              ) : (
                <span />
              )}
            </div>
          );
        })}
        {!rows.length && (
          <div className="px-3 py-4 text-center text-xs ">{emptyLabel ?? text.emptyRows}</div>
        )}
      </Card>
    </div>
  );
}

function CollectionSettingsPanel({
  collection,
  text,
  variables,
  missingVariableLabel,
  onChange,
}: {
  collection: Collection;
  text: Labels;
  variables: Record<string, string>;
  missingVariableLabel: string;
  onChange: (settings: CollectionSettings) => void;
}) {
  const [section, setSection] = useState<"headers" | "auth">("headers");
  const settings = normalizeCollectionSettings(collection.settings);
  const updateAuth = (update: Partial<CollectionAuth>) =>
    onChange({
      ...settings,
      auth: {
        type: update.type ?? settings.auth.type,
        authValue: update.authValue ?? settings.auth.authValue,
        authPassword: update.authPassword ?? settings.auth.authPassword,
        apiKeyName: update.apiKeyName ?? settings.auth.apiKeyName,
        apiKeyValue: update.apiKeyValue ?? settings.auth.apiKeyValue,
        apiKeyLocation: update.apiKeyLocation ?? settings.auth.apiKeyLocation,
      },
    });
  return (
    <Card withBorder flex={1} className="min-h-0 min-w-0 overflow-y-auto!">
      <Stack className="mx-auto w-full max-w-5xl" gap="md">
        <div>
          <Text size="sm" c="dimmed">
            {text.collectionSettings}
          </Text>
          <Text size="lg" fw={600}>
            {collection.name}
          </Text>
          <Text size="sm" c="dimmed">
            {text.collectionSettingsHint}
          </Text>
        </div>
        <Tabs value={section} onChange={(value) => value && setSection(value as typeof section)}>
          <Tabs.List>
            <Tabs.Tab value="headers">
              {text.headers}
              {settings.headers.filter((header) => header.enabled && header.key).length
                ? ` (${settings.headers.filter((header) => header.enabled && header.key).length})`
                : ""}
            </Tabs.Tab>
            <Tabs.Tab value="auth">{text.auth}</Tabs.Tab>
          </Tabs.List>
        </Tabs>
        {section === "headers" ? (
          <PairEditor
            rows={settings.headers}
            label={text.headers}
            addLabel={text.addHeader}
            text={text}
            variables={variables}
            missingVariableLabel={missingVariableLabel}
            keySuggestions={commonHeaders}
            valueSuggestionsByKey={commonHeaderValues}
            onChange={(headers) => onChange({ ...settings, headers })}
          />
        ) : (
          <div className="max-w-2xl space-y-3">
            <label className="block text-xs font-medium">{text.auth}</label>
            <Select
              allowDeselect={false}
              className="w-full max-w-sm"
              value={settings.auth.type}
              onChange={(value) => {
                if (value) updateAuth({ type: value as AuthType });
              }}
              data={[
                { value: "none", label: text.none },
                { value: "bearer", label: text.bearer },
                { value: "basic", label: text.basic },
                { value: "api-key", label: text.apiKey },
              ]}
            />
            {settings.auth.type === "bearer" && (
              <VariableInput
                type="password"
                className="min-w-0"
                variables={variables}
                missingVariableLabel={missingVariableLabel}
                placeholder={text.token}
                value={settings.auth.authValue}
                onChange={(event) => updateAuth({ authValue: event.target.value })}
              />
            )}
            {settings.auth.type === "basic" && (
              <div className="grid gap-2 sm:grid-cols-2">
                <VariableInput
                  className="min-w-0"
                  variables={variables}
                  missingVariableLabel={missingVariableLabel}
                  placeholder={text.username}
                  value={settings.auth.authValue}
                  onChange={(event) => updateAuth({ authValue: event.target.value })}
                />
                <VariableInput
                  type="password"
                  className="min-w-0"
                  variables={variables}
                  missingVariableLabel={missingVariableLabel}
                  placeholder={text.password}
                  value={settings.auth.authPassword}
                  onChange={(event) => updateAuth({ authPassword: event.target.value })}
                />
              </div>
            )}
            {settings.auth.type === "api-key" && (
              <div className="grid gap-2 sm:grid-cols-[1fr_1fr_auto]">
                <VariableInput
                  className="min-w-0"
                  variables={variables}
                  missingVariableLabel={missingVariableLabel}
                  placeholder={text.key}
                  value={settings.auth.apiKeyName}
                  onChange={(event) => updateAuth({ apiKeyName: event.target.value })}
                />
                <VariableInput
                  className="min-w-0"
                  variables={variables}
                  missingVariableLabel={missingVariableLabel}
                  placeholder={text.value}
                  value={settings.auth.apiKeyValue}
                  onChange={(event) => updateAuth({ apiKeyValue: event.target.value })}
                />
                <Select
                  allowDeselect={false}
                  className="w-32 shrink-0"
                  value={settings.auth.apiKeyLocation}
                  onChange={(value) => {
                    if (value === "header" || value === "query") updateAuth({ apiKeyLocation: value });
                  }}
                  data={[
                    { value: "header", label: text.headers },
                    { value: "query", label: text.params },
                  ]}
                />
              </div>
            )}
          </div>
        )}
      </Stack>
    </Card>
  );
}

function AutocompleteInput({
  suggestions,
  variables,
  missingVariableLabel,
  ...props
}: {
  value: string;
  suggestions: string[];
  onChange: (value: string) => void;
  variables?: Record<string, string>;
  missingVariableLabel?: string;
  placeholder?: string;
  "aria-label"?: string;
}) {
  const hint = variableFieldHint(
    props.value,
    variables ?? {},
    missingVariableLabel ?? "Not set in the current environment",
  );
  return (
    <VariableHint content={hint.title}>
      <Autocomplete {...props} data={suggestions} maxDropdownHeight={240} />
    </VariableHint>
  );
}
