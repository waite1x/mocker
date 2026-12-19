FROM --platform=$BUILDPLATFORM node:22-alpine AS frontend

WORKDIR /src/frontend
RUN corepack enable
COPY frontend/package.json frontend/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY frontend/ ./
COPY backend/help/ /src/backend/help/

ARG MOCK_API_PREFIX=/mock
ARG NEXT_PUBLIC_BASE_PATH=
ENV MOCK_API_PREFIX=${MOCK_API_PREFIX}
ENV NEXT_PUBLIC_BASE_PATH=${NEXT_PUBLIC_BASE_PATH}
RUN pnpm build

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS backend

WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
COPY --from=frontend /src/frontend/dist ./web/dist
ARG TARGETOS
ARG TARGETARCH
RUN mkdir -p /out && CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/mock-api ./cmd/server

FROM alpine:3.22 AS runner

RUN addgroup -S -g 10001 app && adduser -S -u 10001 -G app app \
    && mkdir -p /app/data && chown -R app:app /app/data
WORKDIR /app

ENV PORT=3000 \
    HOSTNAME=0.0.0.0 \
    MOCK_API_PREFIX=/mock \
    DATABASE_PATH=/app/data/mock-api.sqlite

COPY --from=backend --chown=app:app /out/mock-api /app/mock-api

USER app
EXPOSE 3000
ENTRYPOINT ["/app/mock-api"]
