---
name: mockapi-api
description: Operate this repository's Mock API Studio through its HTTP APIs. Use when creating, editing, enabling, deleting, importing, exporting, or inspecting mock endpoints, conditional responses, request logs, runtime behavior, or service status.
---

# Mock API Studio API

Use this skill to manage Mock API Studio data through HTTP, without using the web interface or editing its SQLite file directly.

## Workflow

1. Identify the running service origin (for example `http://localhost:3000`) from the user's context, project configuration, or an already running local service. If the deployment uses `NEXT_PUBLIC_BASE_PATH`, include that base path in all management URLs. Do not guess a remote or production host.
2. Check `GET {base}/api/health` before writing. The service currently exposes unauthenticated management APIs; only call a host the user identified or the local project.
3. Read before changing: list or fetch the endpoint and its variants, retain their IDs, and understand that `PUT` replaces the complete endpoint or variant object rather than applying a partial patch. For field schemas and operation details, read [references/api-reference.md](references/api-reference.md).
4. Send JSON with `Content-Type: application/json`; use the API response's `data` or returned ID as the source of truth. On validation errors, inspect `error` and `details`; on 409, resolve the duplicate `(method, path)` pair.
5. After a change, fetch the affected endpoint again. For a behavior change, call the configured runtime mock URL with a representative request and inspect request logs if needed.

## Data behavior to preserve

- Endpoint paths begin with `/`; duplicate method/path pairs are rejected. A method can be `ANY` or a supported HTTP method.
- An endpoint must be enabled and a response variant enabled to serve a mock. Within an endpoint, the first enabled matching variant wins; endpoints are considered in creation order.
- Conditions in each query/header/body group are ANDed. Empty groups impose no condition. Body paths support JSON selectors such as `$.user.id` and XML selectors such as `order.item[0].@_sku`.
- Use the project's API for mutations. Deletion and log clearing are destructive; confirm the requested scope from the user's instruction before issuing them.

## Reference

Read [references/api-reference.md](references/api-reference.md) for the complete endpoint catalog, request schemas, matching rules, import/export shape, and examples.
