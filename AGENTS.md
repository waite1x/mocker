# Project build notes

- `frontend/` is an independent React + Vite project with its own `package.json` and `pnpm-lock.yaml`.
- `backend/` is an independent Go module. The server embeds `backend/web/dist` with `go:embed`.
- The root `package.json` provides commands for both projects. Run `pnpm --dir frontend install --frozen-lockfile`, then `pnpm build` to build the frontend and the single executable.
- The HTTP API and mock runtime are implemented in Go with Gin. SQLite remains the persistent store.
- After changing `MOCK_API_PREFIX`, rebuild the frontend and Go executable so mock routes match the browser configuration. `WEB_SUB_PATH` is read when the Go server starts and does not require a rebuild.
