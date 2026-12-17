# Mock API Studio

Self-hosted API mock service with an independent React 19 + Vite frontend and Go + Gin backend. The frontend is embedded into the Go executable, which serves both the management UI and the mock API. SQLite stores configuration and request history.

The project layout is split into `frontend/` for the React application and `backend/` for the Go module. The root `package.json` provides commands that coordinate both projects.

## Run locally

Requirements: Node.js 20.19+ or 22.13+, pnpm, and Go 1.27+.

```sh
pnpm --dir frontend install --frozen-lockfile
Copy-Item .env.example .env # PowerShell; use cp on macOS/Linux
pnpm build
```

Run `.\mock-api.exe` on Windows or `./mock-api` on macOS/Linux, then open `http://localhost:3000`. The default mock endpoint is `http://localhost:3000/mock`. Root `pnpm build` builds the frontend, copies its output into the Go embed directory, and creates one executable. For frontend development, start the Go API with `pnpm start:backend` and the Vite server with `pnpm dev`; Vite proxies API calls to Go.

On Windows, `pnpm build` creates a GUI-subsystem executable. Double-clicking `mock-api.exe` runs the server in the background without a console window and opens the management page in the default browser. Server logs are written to `%APPDATA%\MockAPIStudio\server.log`; stop the process from Task Manager.

## Docker deployment

Build and start the production container with Docker Compose:

```sh
docker compose up --build -d
```

Open `http://localhost:3000`. Compose stores the SQLite database in the persistent `mock-api-data` volume. To stop the service while keeping its data, run `docker compose down`. To change the host port, set `PORT` in `.env`. `MOCK_API_PREFIX` and `NEXT_PUBLIC_BASE_PATH` are build-time settings; set them in `.env` and rebuild with `docker compose up --build -d` after changing either value.

## Configuration

| Variable | Default | Notes |
| --- | --- | --- |
| `PORT` | `3000` | Listening port used by the Go server. |
| `HOSTNAME` | `0.0.0.0` | Listening address. |
| `MOCK_API_PREFIX` | `/mock` | Public mock route prefix. Set it before building the frontend bundle. |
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

## OpenAPI import

In HTTP Request, open Collection actions → Import OpenAPI. Select a collection and target folder, then preview the changes before applying them. The browser downloads JSON or YAML and external references directly, regardless of the request execution setting. Remote servers must allow browser access through CORS. Local files and folders are also supported.

The browser sends the resolved JSON definition and the target request snapshot to `POST /api/http/openapi/import` for preview and application. The Go service returns the merge and change counts. Collections remain in the browser's project storage. Request parameters, headers and bodies in the selected scope may contain sensitive values, so use a trusted backend.

Applying a sync removes requests missing from the definition within the selected subtree, including manually created requests. Separately linked subfolders are excluded. Compatible saved values are retained. Unsaved edits stay in independent tabs.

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

SQLite is stored as a normal file and committed with SQLite transactions. Run one Go server instance with a persistent writable volume. For multi-replica deployments, replace the storage layer with a shared database. Request bodies are limited to 1 MB, uploaded response files to 5 MB, and the newest 5,000 request logs are retained.

Management endpoints have no authentication, as requested. Deploy on a trusted development network or put network access controls in front of the application.

## Checks

```sh
pnpm --dir frontend install --frozen-lockfile
pnpm typecheck
pnpm test
pnpm lint
pnpm build
```
