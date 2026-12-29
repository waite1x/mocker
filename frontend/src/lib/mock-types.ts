export type HttpMethod = "ANY" | "GET" | "POST" | "PUT" | "PATCH" | "DELETE" | "HEAD" | "OPTIONS";
export type MatchOperator = "equals" | "not_equals" | "contains" | "not_contains" | "exists" | "not_exists" | "regex";
export type MatchCondition = { key: string; operator: MatchOperator; value?: string };
export type ResponseType = "json" | "xml" | "text" | "file" | "empty";

export type MockEndpoint = {
  id: string;
  name: string;
  description: string;
  enabled: boolean;
  method: HttpMethod;
  path: string;
  folderId: string | null;
  variantCount: number;
  enabledVariantCount: number;
  createdAt: string;
  updatedAt: string;
};

export type MockFolder = {
  id: string;
  parentId: string | null;
  parentEndpointId: string | null;
  responseEndpointId: string | null;
  name: string;
  endpointCount: number;
  variantCount: number;
  createdAt: string;
  updatedAt: string;
};

export type MockTreeEndpoint = {
  id: string;
  name: string;
  method: HttpMethod;
  path: string;
  enabled: boolean;
  folderId: string | null;
  variants: Array<{ id: string; name: string; enabled: boolean; position: number; folderId: string | null }>;
};

export type MockManagementTree = { folders: MockFolder[]; endpoints: MockTreeEndpoint[] };

export type MockVariant = {
  id: string;
  endpointId: string;
  folderId: string | null;
  name: string;
  enabled: boolean;
  query: MatchCondition[];
  headers: MatchCondition[];
  bodyFormat: "json" | "xml";
  body: MatchCondition[];
  status: number;
  delayMs: number;
  responseType: ResponseType;
  responseBody: string;
  responseHeaders: Record<string, string>;
  position: number;
  createdAt: string;
  updatedAt: string;
};

export type MockVariantSummary = Omit<MockVariant, "responseBody" | "responseHeaders"> & { responsePreview: string };
export type MockEndpointDetail = Omit<MockEndpoint, "variantCount" | "enabledVariantCount"> & { variants: MockVariantSummary[] };

export type RequestLog = {
  id: string;
  method: string;
  path: string;
  status: number;
  matchedRuleId: string | null;
  matchedRuleName: string | null;
  durationMs: number;
  createdAt: string;
};

export type RequestLogDetails = {
  requestHeaders: Record<string, string[]>;
  requestBody: string;
  requestBodyBase64?: string;
  requestBodyTruncated?: boolean;
  responseHeaders: Record<string, string[]>;
  responseBody: string;
  responseBodyBase64?: string;
  responseBodyTruncated?: boolean;
  matchedEndpointId?: string;
  responseType?: ResponseType;
  matchConditions: {
    query: MatchCondition[];
    headers: MatchCondition[];
    bodyFormat?: string;
    body: MatchCondition[];
  };
};

export type RequestLogDetail = RequestLog & { details: RequestLogDetails };

export const CONTENT_TYPES: Record<ResponseType, string> = {
  json: "application/json; charset=utf-8",
  xml: "application/xml; charset=utf-8",
  text: "text/plain; charset=utf-8",
  file: "application/octet-stream",
  empty: "text/plain; charset=utf-8",
};

export const EMPTY_ENDPOINT = {
  name: "",
  description: "",
  enabled: true,
  method: "GET" as HttpMethod,
  path: "/example",
  folderId: "",
};

export const EMPTY_VARIANT = {
  name: "",
  enabled: true,
  query: [] as MatchCondition[],
  headers: [] as MatchCondition[],
  bodyFormat: "json" as const,
  body: [] as MatchCondition[],
  status: 200,
  delayMs: 0,
  responseType: "json" as ResponseType,
  responseBody: '{\n  "success": true,\n  "message": "Mock response"\n}',
  responseHeaders: {} as Record<string, string>,
};
