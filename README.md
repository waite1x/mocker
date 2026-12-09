# Mock API Studio

Self-hosted API mock service and rule manager built with Next.js 16 App Router, React 19, TypeScript, Tailwind CSS 4 and shadcn/ui components. The interface and management APIs are unauthenticated by design.

## Run locally

Requirements: Node.js 20.9+ and pnpm.

```sh
pnpm install
Copy-Item .env.example .env.local # PowerShell; use cp on macOS/Linux
pnpm dev
```

Open `http://localhost:3000`. The default mock endpoint is `http://localhost:3000/mock`. Set a different `PORT` when starting Next.js to change the listening port.

## Docker deployment

Build and start the production container with Docker Compose:

```sh
docker compose up --build -d
```

Open `http://localhost:3000`. Compose stores the SQLite database in the persistent `mock-api-data` volume. To stop the service while keeping its data, run `docker compose down`. To change the host port, set `PORT` in `.env`. `MOCK_API_PREFIX` and `NEXT_PUBLIC_BASE_PATH` are build-time settings; set them in `.env` and rebuild with `docker compose up --build -d` after changing either value.

## Configuration

| Variable | Default | Notes |
| --- | --- | --- |
| `PORT` | `3000` | Listening port used by `next start` / `next dev`. |
| `HOSTNAME` | `0.0.0.0` | Listening address. |
| `MOCK_API_PREFIX` | `/mock` | Public mock route prefix. It is compiled into the Next.js rewrites, so rebuild after changing it. |
| `NEXT_PUBLIC_BASE_PATH` | empty | Optional application subpath, for example `/tools/mock`. Must be set before building. |
| `DATABASE_PATH` | `data/mock-api.sqlite` | SQLite database file; relative paths are resolved from the working directory. Keep this file on persistent storage. |

For a subpath deployment, set both `MOCK_API_PREFIX` and `NEXT_PUBLIC_BASE_PATH` before `pnpm build`. The mock endpoint is then `<origin><base path><mock prefix>`.

## Features

- Create, edit, enable/disable, search and filter first-level endpoints.
- Enforce a unique `(method, path)` pair. Each endpoint has independently ordered and toggleable conditional responses.
- Import and export nested endpoint and response sets as JSON.
- Match method, path, query parameters, case-insensitive request headers, and JSON or XML request body fields.
- Path syntax: `:id` or `*` matches one segment; `**` matches zero or more segments.
- Body field syntax: JSON `$.user.id`, `$.items[*].sku`, `$.items[0].sku`; XML `order.id`, `order.item[0].@_sku`, `order.item[0].#text`.
- Conditions support equals, contains, regular expressions and exists. Conditions in a group use AND; wildcard body selectors match when any selected value satisfies the condition.
- Return JSON, XML, text, an uploaded file (up to 5 MB), or an empty body. JSON and XML responses are validated before saving, and the matching Content-Type is added automatically unless overridden.
- Endpoints are checked in creation order; within an endpoint the first enabled matching response wins. If none match, the next matching endpoint is checked. Unmatched requests return JSON 404.
- Browse request logs, filter and paginate them, clear logs, and check `/api/health`.

## API routes

`tests/http/xml-matching.http` contains a REST Client request sequence for importing a sample XML mock and checking strict matches, fallback matches, body mismatches, and invalid XML. Run the import request once, then run the runtime requests individually. The sample endpoint uses the reserved path `/__http-test__/xml-orders`.

- `GET /api/endpoints`: list endpoints; filters: `search`, `method`, `enabled`.
- `POST /api/endpoints`: create a unique method/path endpoint; duplicates return 409.
- `GET /api/endpoints/:id`, `PUT /api/endpoints/:id`, `DELETE /api/endpoints/:id`.
- `PATCH /api/endpoints/:id/toggle`: `{ "enabled": false }`.
- `POST /api/endpoints/:id/variants`: add a condition response.
- `GET /api/endpoints/:id/variants/:variantId`, `PUT`, `DELETE`.
- `PATCH /api/endpoints/:id/variants/:variantId/toggle`.
- `POST /api/endpoints/:id/variants/reorder`: reorder the response conditions.
- `POST /api/endpoints/bulk`: `{ "ids": ["..."] }` bulk delete.
- `GET /api/endpoints/export`; `POST /api/endpoints/import`: import/export nested endpoint bundles.
- `GET /api/requests`: filters `search`, `method`, `status=success|error`, `page`, `limit`.
- `DELETE /api/requests`: clear request history.
- `GET /api/dashboard`, `GET /api/health`.
- Runtime mocks are served under `MOCK_API_PREFIX` for `GET`, `POST`, `PUT`, `PATCH`, `DELETE`, `HEAD`, and `OPTIONS`.

## Storage and deployment

SQLite is stored as a normal file and written atomically after each change. This implementation keeps the SQLite database in a single Node.js process; run one application instance with a persistent writable volume. For multi-replica deployments, replace the storage adapter with a shared database. Request bodies are limited to 1 MB, uploaded response files to 5 MB, and the newest 5,000 request logs are retained.

Management endpoints have no authentication, as requested. Deploy on a trusted development network or put network access controls in front of the application.

## Checks

```sh
pnpm typecheck
pnpm test
pnpm lint
pnpm build
```
