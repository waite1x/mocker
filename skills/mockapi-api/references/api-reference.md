# Mock API Studio HTTP API reference

仅在用户明确指定服务器和 Mock Server 项目 ID 后，按 SKILL.md 验证项目。{P} 代表该服务器部署路径下的 /api/projects/{projectId}。所有操作限于该项目。

Use `Content-Type: application/json` and JSON request bodies. IDs are server-generated; retain IDs returned by create/list/get calls. `PUT` requires the complete schema object.

## 目录与树

- `GET {P}/tree` 返回 data 下的 folders 和 endpoints，后者含 variants。用 ID 关联父子节点。`GET {P}/folders` 单独列出目录。
- `POST {P}/folders` 发送 `{"name":"订单"}`，读取 data.id。子目录加 parentId，直接挂在接口下的响应目录改用 parentEndpointId。名称 1–100 字符。接口的 folderId 指向普通目录，响应的 folderId 只能指向同一接口拥有的目录，直接挂载用 null。
- `PUT {P}/folders/{id}` 发 `{"name":"新名称"}` 只重命名。`DELETE {P}/folders/{id}` 会提升子节点，删除后重读树。
- `POST {P}/tree/move` 示例 `{"type":"variant","id":"V","endpointId":"E","parentType":"folder","parentId":"F"}`。替换为真实 ID。响应移回所属接口用 parentType=endpoint 和 parentId=E。移动 endpoint 或 folder 时省略 endpointId，普通节点可移至 folder 或 root（根省略 parentId）。不能跨响应归属、移入自身或后代，已在目标位置则跳过。
- `GET {P}/endpoints?folderId=F` 按目录查询。导入可加 `?folderId=F` 指定普通目录。单项非空 folderPath 为从根开始的名称数组，最多 20 层，会覆盖查询参数。导入重建 ID 并清空响应 folderId，若需恢复响应分组，按原树重新创建目录和移动响应。

## Endpoint management

| Method and path | Behavior |
| --- | --- |
| `GET {P}/endpoints` | List endpoint records. Optional filters: `search` (name/path/description), `method`, `enabled=true|false`. Returns `{ data: [...] }`. |
| `POST {P}/endpoints` | Create an endpoint; returns `{ data }` with status 201. Duplicate `(method,path)` returns 409. |
| `GET {P}/endpoints/{id}` | Fetch endpoint detail and response summaries; response bodies/headers are represented by preview only. |
| `PUT {P}/endpoints/{id}` | Replace endpoint fields. |
| `DELETE {P}/endpoints/{id}` | Delete endpoint and its variants; returns `{ success: true }`. |
| `PATCH {P}/endpoints/{id}/toggle` | Set enabled state with `{ "enabled": true }`. |
| `POST {P}/endpoints/bulk` | Delete up to 500 IDs with `{ "ids": ["..."] }`; returns `{ "deleted": n }`. |
| `GET {P}/endpoints/export` | Export all endpoints and full variants as `{ "version": 2, "exportedAt": "...", "endpoints": [...] }`. |
| `POST {P}/endpoints/import` | Import 1–500 nested endpoint bundles atomically; body is `{ "endpoints": [...] }`. Returns `{ "imported": n }`. Duplicate endpoint pair returns 409 and the batch is rolled back. |

Endpoint create/update fields:

```json
{
  "name": "Get user",
  "description": "Optional description",
  "enabled": true,
  "method": "GET",
  "path": "/users/:id"
}
```

- `name`: required, non-empty, at most 100 characters.
- `description`: optional, defaults to `""`, at most 500 characters.
- `enabled`: optional boolean, defaults to `true`.
- `method`: one of `ANY`, `GET`, `POST`, `PUT`, `PATCH`, `DELETE`, `HEAD`, `OPTIONS`.
- `path`: required, starts with `/`, at most 500 characters, cannot contain query or fragment. Repeated slashes and trailing slashes are normalized.
- Path segments `:name` and `*` each match one segment; `**` matches zero or more segments.

## Conditional responses (variants)

| Method and path | Behavior |
| --- | --- |
| `POST {P}/endpoints/{id}/variants` | Add a response variant; returns `{ data }` with status 201. |
| `GET {P}/endpoints/{id}/variants/{variantId}` | Fetch full variant, including response body and headers. |
| `PUT {P}/endpoints/{id}/variants/{variantId}` | Replace the full variant object. |
| `DELETE {P}/endpoints/{id}/variants/{variantId}` | Delete variant; returns `{ success: true }`. |
| `PATCH {P}/endpoints/{id}/variants/{variantId}/toggle` | Set enabled state with `{ "enabled": false }`. |
| `POST {P}/endpoints/{id}/variants/reorder` | Set exact order with `{ "ids": ["variant-id-1", "variant-id-2"] }`. IDs must contain every variant of the endpoint exactly once; invalid order returns 422. |

Full variant object:

```json
{
  "name": "Default response",
  "enabled": true,
  "query": [],
  "headers": [],
  "bodyFormat": "json",
  "body": [],
  "status": 200,
  "responseType": "json",
  "responseBody": "{\"ok\":true}",
  "responseHeaders": {}
}
```

- `query`, `headers`, `body` are arrays of `{ "key": "...", "operator": "equals|contains|exists|regex", "value": "..." }`. `value` may be omitted only for `exists`.
- Query keys match query parameter names; header keys match request headers case-insensitively.
- `bodyFormat` is `json` or `xml`. JSON body selectors support forms such as `$.user.id`, `$.items[*].sku`, and `$.items[0].sku`. XML selectors use paths such as `order.id`, `order.item[0].@_sku`, and `order.item[0].#text`.
- Up to 50 conditions per group. Conditions within each group are ANDed; wildcard selectors match if any selected value satisfies the condition.
- `status`: integer from 200 through 599. `responseType`: `json`, `xml`, `text`, `file`, or `empty`.
- Serialize JSON once into the string `responseBody`. XML must also parse when non-empty. For files serialize an object with `name`, `mimeType`, and standard base64 `data` into that string. Maximum decoded file size is 5 MiB and responseBody is limited to 7,000,000 bytes. `responseHeaders` is a string map.
- Matching tries variants by position. A query/header/body group with no conditions imposes no constraint. `equals`, `contains`, `regex`, and `exists` compare extracted values. Invalid request JSON/XML does not match a body-constrained variant.

## Import and export

普通接口和响应的新增、更新请求体上限为 1 MiB，包含 JSON 转义和 Base64 开销。批量导入上限为 25 MiB，每批 1–500 个接口，每个接口最多 500 个响应。导入时显式写出接口的 enabled。导入只新增，已有接口使用 PUT 更新，遇到 409 不要先删除原接口。

Each item under `endpoints` in an import bundle has endpoint fields and a `variants` array of complete variant objects:

```json
{
  "endpoints": [
    {
      "name": "Get user",
      "description": "",
      "enabled": true,
      "method": "GET",
      "path": "/users/:id",
      "variants": [
        {
          "name": "Default response",
          "enabled": true,
          "query": [],
          "headers": [],
          "bodyFormat": "json",
          "body": [],
          "status": 200,
          "responseType": "json",
          "responseBody": "{\"id\":\"demo\"}",
          "responseHeaders": {}
        }
      ]
    }
  ]
}
```

Export shape includes `version`, `exportedAt`, and `endpoints`. Import accepts the `endpoints` array, not the full export wrapper. It creates new IDs, so do not assume imported endpoint or variant IDs match the source.

## Request logs and status

| Method and path | Behavior |
| --- | --- |
| `GET {P}/requests` | Returns `{ logs, total, page, limit }`. Filters: `search` (path/matched response name), `method`, `status=success|error`, `page`, `limit` (1–100; default 25). |
| `DELETE {P}/requests` | Clears all request history and returns `{ success: true }`. |
| `GET {P}/dashboard` | Counts endpoints, variants, requests, errors and returns up to 8 recent logs. |

Only the newest 5,000 request logs are retained. A log contains `id`, `method`, `path`, `status`, `matchedRuleId`, `matchedRuleName`, `durationMs`, and `createdAt`.

## Runtime mock requests

Send requests only to {base}{mockPrefix}/{projectId}{mock-path}. Read mockPrefix from GET {P}. Never follow redirects.

Runtime request body limit is 1 MB. Unmatched requests return JSON 404; unmatched `OPTIONS` returns 204. CORS allows all origins. A matching response's configured headers are used, with a response-type Content-Type added if absent. For `HEAD` or status 204/205/304, the runtime suppresses the response body.

## Errors

- `400`: unreadable/malformed request body or invalid simple payload (such as a non-boolean `enabled`).
- `404`: endpoint or variant ID was not found.
- `409`: endpoint method/path already exists.
- `413`: request body exceeds endpoint limit.
- `422`: schema validation failure, returned with `{ "error": "...", "details": [...] }`, or invalid variant order.
