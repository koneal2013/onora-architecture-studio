# Stage 1: Build standalone React 19 + Vite 8 frontend
FROM node:22-alpine AS frontend-build
WORKDIR /src/frontend
RUN corepack enable && corepack prepare pnpm@9.12.0 --activate
COPY frontend/package.json frontend/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY frontend/ ./
RUN pnpm build

# Stage 2: Build pure-stdlib Go 1.26 backend binary
FROM golang:1.26-alpine AS backend-build
WORKDIR /src/backend
COPY backend/go.mod ./
COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/onora-studio ./cmd/server

# Stage 3: Minimal non-root runtime serving API + SSE + static frontend
FROM alpine:3.21
RUN apk add --no-cache ca-certificates && adduser -D -H -u 10001 studio
WORKDIR /srv
COPY --from=backend-build /out/onora-studio /usr/local/bin/onora-studio
COPY --from=frontend-build /src/frontend/dist /srv/dist
RUN mkdir -p /data && chown -R studio:studio /data /srv

USER studio
ENV PORT=8095 \
    ONORA_STATIC_DIR=/srv/dist \
    ONORA_GAME_DATA_DIR=/data

EXPOSE 8095
VOLUME ["/data"]
ENTRYPOINT ["/usr/local/bin/onora-studio"]
