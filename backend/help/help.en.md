# Mock API Help

On desktop, click Copy ID to copy the project ID. The desktop app sends HTTP requests through its built-in Go client. Browser transport is available in the web app.

Use the Mock Server sidebar to create, switch or rename a project. Click **ID** to copy its ID. Each project has independent routes, responses and logs. For a route `/users/42`, call `/mock/{projectId}/users/42` with the configured prefix. HTTP Request and Mock Server share database-backed projects. Collections, environments, request history, and tabs are stored in the same SQLite database; requests can still be sent from the browser or server.

## Creating a Mock API

Mock APIs can share an HTTP method and path. Matching checks endpoints in creation order and returns the first enabled response whose conditions match. Paths support literal segments, `:parameters`, `*` for one segment, and `**` for multiple segments. For example, `/users/:id` matches `/users/42`.

An API can have multiple response variants. Variants are checked in list order. Every query, header, and body condition in a variant must match. A variant without conditions can serve as the default response.

## Condition types

- **Query parameters** match URL parameters by name. Repeated parameters are checked individually.
- **Request headers** match by header name, which is case-insensitive.
- **Body conditions** use a field path in the selected JSON or XML format. The request body is parsed only when body conditions are configured.

Choose **equals**, **contains**, **regex**, or **exists** for each condition. **Exists** only checks whether the path resolves to a value and does not need a comparison value. If a path resolves to multiple values, any one matching value satisfies that condition.

## JSON paths

Paths start at the JSON root and support dot notation, array indexes, wildcards, and the optional `$` root marker. Property names are case-sensitive.

```json
{
  "user": { "id": 42 },
  "items": [{ "sku": "A-1" }, { "sku": "B-2" }]
}
```

| Path | Value matched |
| --- | --- |
| `$.user.id` or `user.id` | `42` |
| `items[0].sku` | `A-1` |
| `$.items[*].sku` | Each item's `sku` |
| `items.*.sku` | `sku` on every direct child of an object or array |

Bracket notation also supports property names with special characters, such as `$.user['display-name']`. Array indexes start at `0`. `*` visits the direct children of the current object or array.

## XML paths

XML paths start with the root element name and use dots between element levels. Use `@_attributeName` for attributes. Text-only elements resolve to their text. For elements with attributes or child elements, use `#text` to match their text content.

```xml
<order id="A-7">
  <item><sku>A-1</sku></item>
  <item><sku>B-2</sku></item>
</order>
```

| Path | Value matched |
| --- | --- |
| `order.@_id` | `A-7` |
| `order.item[0].sku` | `A-1` |
| `order.item[*].sku` | Each item's `sku` |
| `order.item[1].sku` | `B-2` |

Repeated elements with the same name form an array, so use an index or `[*]` to select them. XML element and attribute names are case-sensitive. The path does not need a `$` prefix.

## Requests and responses

The request body must be valid JSON or XML to match body conditions in that format. Unmatched requests return 404 and appear in request logs. Responses can return JSON, XML, text, a file, or an empty body. JSON and XML response bodies are validated when saved.
