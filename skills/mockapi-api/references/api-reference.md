# Mock API Studio HTTP API reference

All paths below are relative to the application base path. For example, if `NEXT_PUBLIC_BASE_PATH=/tools/mock`, the management URL for endpoint listing is `/tools/mock/api/endpoints`. The application defaults to origin `http://localhost:3000` and an empty base path. Management responses are JSON except export, which returns a downloadable JSON attachment. The management API currently has no authentication.

Use `Content-Type: application/json` and JSON request bodies. IDs are server-generated; retain IDs returned by create/list/get calls. `PUT` requires the complete schema object.

## Endpoint management

| Method and path | Behavior |
| --- | --- |
| `GET /api/endpoints` | List endpoint records. Optional filters: `search` (name/path/description), `method`, `enabled=true|false`. Returns `{ data: [...] }`. |
| `POST /api/endpoints` | Create an endpoint; returns `{ data }` with status 201. Duplicate `(method,path)` returns 409. |
| `GET /api/endpoints/{id}` | Fetch endpoint detail and response summaries; response bodies/headers are represented by preview only. |
| `PUT /api/endpoints/{id}` | Replace endpoint fields. |
| `DELETE /api/endpoints/{id}` | Delete endpoint and its variants; returns `{ success: true }`. |
| `PATCH /api/endpoints/{id}/toggle` | Set enabled state with `{ "enabled": true }`. |
| `POST /api/endpoints/bulk` | Delete up to 500 IDs with `{ "ids": ["..."] }`; returns `{ "deleted": n }`. |
| `GET /api/endpoints/export` | Export all endpoints and full variants as `{ "version": 2, "exportedAt": "...", "endpoints": [...] }`. |
| `POST /api/endpoints/import` | Import 1–500 nested endpoint bundles atomically; body is `{ "endpoints": [...] }`. Returns `{ "imported": n }`. Duplicate endpoint pair returns 409 and the batch is rolled back. |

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
| `POST /api/endpoints/{id}/variants` | Add a response variant; returns `{ data }` with status 201. |
| `GET /api/endpoints/{id}/variants/{variantId}` | Fetch full variant, including response body and headers. |
| `PUT /api/endpoints/{id}/variants/{variantId}` | Replace the full variant object. |
| `DELETE /api/endpoints/{id}/variants/{variantId}` | Delete variant; returns `{ success: true }`. |
| `PATCH /api/endpoints/{id}/variants/{variantId}/toggle` | Set enabled state with `{ "enabled": false }`. |
| `POST /api/endpoints/{id}/variants/reorder` | Set exact order with `{ "ids": ["variant-id-1", "variant-id-2"] }`. IDs must contain every variant of the endpoint exactly once; invalid order returns 422. |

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
- JSON and XML `responseBody` must parse when non-empty. File response body is a JSON object with `name`, `mimeType`, and base64 `data`; files are limited to 5 MB by the UI. The response body field accepts at most 7,000,000 characters. `responseHeaders` is a string map.
- Matching tries variants by position. A query/header/body group with no conditions imposes no constraint. `equals`, `contains`, `regex`, and `exists` compare extracted values. Invalid request JSON/XML does not match a body-constrained variant.

## Import and export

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
| `GET /api/requests` | Returns `{ logs, total, page, limit }`. Filters: `search` (path/matched response name), `method`, `status=success|error`, `page`, `limit` (1–100; default 25). |
| `DELETE /api/requests` | Clears all request history and returns `{ success: true }`. |
| `GET /api/dashboard` | Counts endpoints, variants, requests, errors and returns up to 8 recent logs. |
| `GET /api/health` | `{ "status": "ok", "timestamp": "..." }` when storage is ready; otherwise HTTP 503. |

Only the newest 5,000 request logs are retained. A log contains `id`, `method`, `path`, `status`, `matchedRuleId`, `matchedRuleName`, `durationMs`, and `createdAt`.

## Runtime mock requests

Send the method and path to `{origin}{basePath}{MOCK_API_PREFIX}{mock-path}`. Default prefix is `/mock`; for example, `GET http://localhost:3000/mock/users/42`. Supported methods: `GET`, `POST`, `PUT`, `PATCH`, `DELETE`, `HEAD`, `OPTIONS`. The runtime also has a direct internal route under `/api/runtime/...`.

Example curl calls (replace origin/base path as appropriate):

```sh
curl -sS http://localhost:3000/api/health
curl -sS 'http://localhost:3000/api/endpoints?search=users'
curl -sS -X POST http://localhost:3000/api/endpoints \
  -H 'Content-Type: application/json' \
  -d '{"name":"Get user","description":"","enabled":true,"method":"GET","path":"/users/:id"}'
curl -sS http://localhost:3000/mock/users/42
curl -sS 'http://localhost:3000/api/requests?limit=10'
```

Runtime request body limit is 1 MB. Unmatched requests return JSON 404; unmatched `OPTIONS` returns 204. CORS allows all origins. A matching response's configured headers are used, with a response-type Content-Type added if absent. For `HEAD` or status 204/205/304, the runtime suppresses the response body.

## Errors

- `400`: unreadable/malformed request body or invalid simple payload (such as a non-boolean `enabled`).
- `404`: endpoint or variant ID was not found.
- `409`: endpoint method/path already exists.
- `413`: request body exceeds endpoint limit.
- `422`: schema validation failure, returned with `{ "error": "...", "details": [...] }`, or invalid variant order.
- `503` from health: database unavailable.
