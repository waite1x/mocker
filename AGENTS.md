# Project build notes

- The frontend is a React + Vite application. `pnpm build:web` creates `web/dist`.
- The Go server embeds `web/dist` with `go:embed`; run `pnpm build` to build both the frontend and the single executable.
- The HTTP API and mock runtime are implemented in Go with Gin. SQLite remains the persistent store.
- After changing `MOCK_API_PREFIX` or `NEXT_PUBLIC_BASE_PATH`, rebuild the frontend and the Go executable so the browser routes match the server configuration.
