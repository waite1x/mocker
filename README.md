# ReqMocker

ReqMocker runs a Gin management API and mock server. Use the embedded React frontend in a browser, start the optional system tray build, or use the native NSGo desktop window.

| Mode | Development | Build | Executable |
| --- | --- | --- | --- |
| Server + Web | `pnpm start:backend` and `pnpm dev` | `pnpm build` | `mock-api` |
| Web + system tray | `pnpm build` then `pnpm start:tray` | `pnpm build:tray` | `ReqMocker` |
| Server + desktop | `pnpm start:desktop` | `pnpm build:desktop` | `mock-desktop` |

Windows executables have the `.exe` suffix. The tray build opens the Web interface in the default browser and keeps the service in the system tray. Its menu opens the page again or shuts down ReqMocker cleanly. When no graphical desktop is available, it runs as an HTTP service without trying to create a tray icon or open a browser. Set `REQMOCKER_HEADLESS=1` to force this mode. Building the tray target requires CGO and a C compiler. The tray library uses the Linux StatusNotifierItem/D-Bus interface, which some desktop environments may hide unless a tray extension is installed.

Run the NSGo desktop app with `pnpm start:desktop`, which uses `nsgo dev`. It starts the API and mock listener in the same process and shuts them down on exit. The default desktop listener uses loopback and asks the OS for an available port; an explicit `PORT` value is preserved. Set `REQMOCKER_HOST` to override the address. Under 服务连接 enter the server URL including any Web subpath, such as `https://example.org/reqmocker`. The client adds `/api` and saves a verified address beside the database in `desktop-server`. Use 使用本机服务 to switch back.

HTTP requests use the local API by default. The server option routes execution through the selected server, subject to its loopback restriction. Both modes save request and response history to the selected project. Only connect to a server you trust. Press Ctrl+T for a new request, Ctrl+Enter to send, Ctrl+W to close a tab, Ctrl+S to save, and Ctrl+R to refresh. Use Command on macOS.

The release workflow packages Windows and macOS ZIP archives and Linux tarballs for AMD64 and ARM64. Extract the entire archive to a writable folder and keep the `portable` marker beside the executable or macOS app. Relative paths including the default SQLite database resolve from this folder. The macOS bundle uses an ad hoc signature and is not notarized.

In 请求集合, right-click a collection to manage folders, default authentication and shared headers. Drag a request onto a folder to move it or onto a sibling to reorder it. Choose 导入或同步 OpenAPI to preview changes from a URL, JSON or YAML before applying them. On desktop, choose one file or a folder of documents; folder imports let you pick the main JSON or YAML document and resolve local references under the selected folder. Single-file imports resolve local references beside that file. The in-process API parses the specification and the selected server prepares the import. Enabling Basic Auth for a linked source saves its credentials in the project on that server.

Open request tabs and responses are saved locally under `desktop-server.tabs` beside the database when switching projects or exiting. This data can include request credentials. File uploads require reselecting files after restart. Treat the extracted data directory as private.

Press F1 for the offline guide or Ctrl+, for Preferences (Command+, on macOS). Language, appearance and the active project follow the connected server's Web settings. The accent color stays on this device. The project picker in the toolbar switches projects while keeping the current page open. In the Mock folder tree, drag endpoints and responses between compatible folders, right-click a row to move, duplicate and reorder them. Access logs link captured match conditions to the corresponding response editor.

All three modes use the same database schema. Run one mode at a time on a given port. Set an absolute `DATABASE_PATH` to share data when switching between development commands (working directory `backend/`) and binaries started elsewhere.

## Code layout

- `backend/cmd/server` supplies the embedded Vite build from `backend/web` to the shared server. The React source is in `frontend/`.
- `backend/cmd/desktop` starts the native views in `backend/internal/desktop`. This build needs no web bundle.
- `backend/internal/application` owns configuration, the listener, the SQLite store and shutdown.
- `backend/internal/mockapi` contains project-scoped storage, validation, matching, outgoing HTTP execution, OpenAPI merging and Gin handlers. Native views call Go methods directly. Both clients use the same workspace JSON format.

Run `go -C backend test ./...` for the Go suite, including NSGo interaction tests and API integration checks.

## Run locally

Use Go 1.27.5 or later. The Web build also requires Node.js 22.13+ and pnpm.

```sh
pnpm --dir frontend install --frozen-lockfile
Copy-Item .env.example .env # PowerShell; use cp on macOS/Linux
pnpm build
```

Run `.\mock-api.exe` on Windows or `./mock-api` on macOS/Linux, then open `http://localhost:3000`. The default mock endpoint is `http://localhost:3000/mock/{projectId}`. Root `pnpm build` builds the frontend, copies its output into the Go embed directory, and creates one server executable. Run `pnpm build:tray` to create the browser plus tray application. For frontend development, start the Go API with `pnpm start:backend` and the Vite server with `pnpm dev`; Vite proxies API calls to Go.

On Windows, `pnpm build` creates a GUI-subsystem server executable. Double-clicking `mock-api.exe` runs the server in the background without a console window and opens the management page in the default browser. Server logs are written to `%APPDATA%\ReqMocker\server.log`. The tray build displays the ReqMocker icon in the notification area and offers an explicit Exit command.

## Docker deployment

Build and start the production container with Docker Compose:

```sh
docker compose up --build -d
```

Open `http://localhost:3000`. Compose stores the SQLite database in the persistent `mock-api-data` volume. To stop the service while keeping its data, run `docker compose down`. To change the host port, set `PORT` in `.env`. Set `MOCK_API_PREFIX` and `WEB_SUB_PATH` in `.env` to configure the mock route and serve the app under a path such as `/tools/mock`; both values are read when the container starts, so changing either does not require a rebuild.

## Release builds

Pushing a semantic version tag such as `v1.2.3` (or `v1.2.3-beta.1`) runs `.github/workflows/release.yml`. The workflow builds the server and embedded web frontend for each supported platform, uploads server packages and archives to a GitHub Release, and pushes a multi-architecture Docker image to Docker Hub.

| Platform | Architectures | Installers | Portable archive |
| --- | --- | --- | --- |
| macOS | `amd64`, `arm64` | `.pkg` | `reqmocker-<version>-macos-<arch>.tar.gz` |
| Windows | `amd64`, `arm64` | `-setup.exe` | `reqmocker-<version>-windows-<arch>.zip` |
| Linux | `amd64`, `arm64` | — | `reqmocker-<version>-linux-<arch>.tar.gz` |

Each release image includes six portable archives in `/app/downloads`. Choose **Download local version** in the header and select the operating system and architecture to download a Windows ZIP or a macOS or Linux tar.gz archive. Windows and macOS installers remain available on GitHub Releases. For local builds, put portable archives in the repository's `downloads/` directory before building the image, or mount a read-only archive directory at `/app/downloads` at runtime.

Use `GET <WEB_SUB_PATH>/api/downloads` to list packages. Each entry in `data` contains `os`, `arch`, `version`, `format`, and `filename`. Download a listed file with `GET <WEB_SUB_PATH>/api/downloads/<filename>`. An empty or missing directory returns an empty list.

The Docker job builds `linux/amd64` and `linux/arm64` from the root `Dockerfile` and pushes version, `major.minor`, and `latest` tags for stable releases, plus `sha-<short>` tags. Configure these repository settings before the first tag push:

- Secret `DOCKERHUB_USERNAME`: Docker Hub account name.
- Secret `DOCKERHUB_TOKEN`: Docker Hub access token with read and write permission.
- Optional variable `DOCKERHUB_REPOSITORY`: image name without the registry, for example `waite1x/reqmocker`. It defaults to `<DOCKERHUB_USERNAME>/reqmocker`.


## Configuration

| Variable | Default | Notes |
| --- | --- | --- |
| `PORT` | `3000` | Listening port used by the Go server. |
| `HOSTNAME` | `0.0.0.0` | Listening address. |
| `REQMOCKER_HOST` | empty | Listening address override. The tray build defaults to `127.0.0.1` for local access. |
| `MOCK_API_PREFIX` | `/mock` | Public mock route prefix. Read at server startup; copied API URLs use the runtime value. |
| `WEB_SUB_PATH` | empty | Optional application subpath, for example `/tools/mock`. Read at server startup; no rebuild is needed. |
| `DOWNLOADS_DIR` | `downloads` | Directory containing public release packages, relative to the server working directory or an absolute path. |
| `DATABASE_PATH` | `data/mock-api.sqlite` | SQLite database file; relative paths are resolved from the working directory. Keep this file on persistent storage. |

The application uses this single SQLite file for all projects, mock APIs, request logs, HTTP Request collections, environments, history, tabs, and application preferences. Projects are logical scopes within the database; HTTP Request sends traffic from the browser or server according to the selected environment. Existing browser-local HTTP Request data is not imported.

For a subpath deployment, set `WEB_SUB_PATH` and `MOCK_API_PREFIX` when starting the server. The web app and mock endpoint then use `<origin><base path>` and `<origin><base path><mock prefix>/{projectId}` respectively.

## Features

- Create, edit, enable/disable, search and filter first-level endpoints.
- Allow multiple endpoints to share a `(method, path)` pair. Matching checks endpoints in creation order and uses the first enabled matching response.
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

Imported request URLs use the `{{baseUrl}}` environment variable. On the first import, its value is initialized from the first applicable OpenAPI server URL, including server-variable defaults. If the active environment already has `baseUrl`, its value is kept. Operations with a different server override keep their absolute URL. OpenAPI path variables keep their `{name}` syntax and are listed under Params → Path parameters.

The browser sends the resolved JSON definition and the target request snapshot to `POST /api/http/openapi/import` for preview and application. The Go service returns the merge and change counts. Collections, environments, request history, and tabs are stored in the configured SQLite database. Request parameters, headers and bodies in the selected scope may contain sensitive values, so use a trusted backend.

Applying a sync removes requests missing from the definition within the selected subtree, including manually created requests. Separately linked subfolders are excluded. Compatible saved values are retained. Unsaved edits stay in independent tabs.

## API routes

Use the Mock Server sidebar to create, select, rename and copy a project ID. Existing mock data belongs to the initial project. New project IDs are snowflake IDs encoded as base62 (`0-9A-Za-z`); existing UUID project IDs remain valid. The browser lists and creates projects via `GET /api/projects` and `POST /api/projects`. Read or rename one via `GET /api/projects/:projectId` or `PUT /api/projects/:projectId`. Create and rename accept `{"name":"Orders"}`. Project IDs scope data, not authentication.

`GET /api/settings` and `PUT /api/settings/:key` store application preferences. `GET /api/projects/:projectId/http-data` and `PUT /api/projects/:projectId/http-data/:key` store HTTP Request workspace data in the same database.

Update legacy management URLs as shown below. Runtime URLs now include the project ID, e.g. `/mock/:projectId/users/42`. The endpoint path stays `/users/:id`. HTTP Request uses the same database-backed projects as Mock Server.

`tests/http/xml-matching.http` contains a REST Client request sequence for importing a sample XML mock and checking strict matches, fallback matches, body mismatches, and invalid XML. Run the import request once, then run the runtime requests individually. The sample endpoint uses the reserved path `/__http-test__/xml-orders`.

- `GET /api/projects/:projectId/endpoints`: list endpoints; filters: `search`, `method`, `enabled`.
- `POST /api/projects/:projectId/endpoints`: create an endpoint; endpoints with the same method and path are allowed.
- `GET /api/projects/:projectId/endpoints/:id`, `PUT /api/projects/:projectId/endpoints/:id`, `DELETE /api/projects/:projectId/endpoints/:id`.
- `PATCH /api/projects/:projectId/endpoints/:id/toggle`: `{ "enabled": false }`.
- `POST /api/projects/:projectId/endpoints/:id/variants`: add a condition response.
- `GET /api/projects/:projectId/endpoints/:id/variants/:variantId`, `PUT`, `DELETE`.
- `PATCH /api/projects/:projectId/endpoints/:id/variants/:variantId/toggle`.
- `POST /api/projects/:projectId/endpoints/:id/variants/reorder`: reorder the response conditions.
- `POST /api/projects/:projectId/endpoints/bulk`: `{ "ids": ["..."] }` bulk delete.
- `GET /api/projects/:projectId/endpoints/export`; `POST /api/projects/:projectId/endpoints/import`: import/export nested endpoint bundles.
- `GET /api/projects/:projectId/requests`: filters `search`, `method`, `status=success|error`, `page`, `limit`.
- `DELETE /api/projects/:projectId/requests`: clear request history.
- `GET /api/projects/:projectId/dashboard`, `GET /api/health`.
- Runtime mocks are served under `<WEB_SUB_PATH><MOCK_API_PREFIX>/:projectId` for `GET`, `POST`, `PUT`, `PATCH`, `DELETE`, `HEAD`, and `OPTIONS`. Responses support cross-origin browser requests, including credentialed requests and preflight responses; custom mock response headers are exposed to browser clients.

## Storage and deployment

Keep the single SQLite file at `DATABASE_PATH` on persistent writable storage when mounting, backing up or restoring data. It contains the project catalog and all project and application data. Run one Go server instance with that volume. For multi-replica deployments, replace the storage layer with a shared database. Request bodies are limited to 1 MB, uploaded response files to 5 MB, and the newest 5,000 request logs are retained.

Management endpoints have no authentication, as requested. Deploy on a trusted development network or put network access controls in front of the application.

## Checks

```sh
pnpm --dir frontend install --frozen-lockfile
pnpm typecheck
pnpm test
pnpm lint
pnpm build
```
