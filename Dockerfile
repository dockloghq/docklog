# Stage 1: Build the Vue frontend
FROM node:22-alpine AS frontend-builder
WORKDIR /app/frontend
RUN npm install -g pnpm@10.5.2
COPY frontend/package.json frontend/pnpm-lock.yaml ./
RUN --mount=type=cache,id=pnpm,target=/root/.local/share/pnpm/store \
    pnpm install --frozen-lockfile --config.minimum-release-age=0
COPY frontend/ ./
RUN pnpm run build

# Stage 2: Build the Go backend (build entire package, not main.go alone)
FROM golang:1.27-alpine AS backend-builder
WORKDIR /app
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download
COPY . .
COPY --from=frontend-builder /app/frontend/dist ./frontend/dist

ARG TARGETOS=linux
ARG TARGETARCH
ARG DOCKLOG_VERSION=1.2.0
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w -X 'docklog/cli.Version=${DOCKLOG_VERSION}'" -o docklog .

# Stage 3: Small image for agents (--target agent). It cannot open Compose files.
FROM alpine:3.21 AS agent
WORKDIR /app
RUN apk add --no-cache ca-certificates
COPY --from=backend-builder /app/docklog /usr/local/bin/docklog
COPY --from=frontend-builder /app/frontend/dist ./frontend/dist
COPY --from=backend-builder /app/settings ./settings

# Keeps users and settings in a volume, even when none was given
VOLUME /app/data

EXPOSE 8000
# The long start period leaves time to compact a large database after an update
HEALTHCHECK --interval=30s --timeout=5s --start-period=5m --retries=3 \
    CMD port="${PORT:-8000}"; wget -q -O /dev/null "http://127.0.0.1:${port#:}/healthz" || exit 1
CMD ["docklog", "server"]

# Stage 4: The full image, and the default
FROM agent
# The Docker CLI and Compose deploy the stacks of the Compose page
RUN apk add --no-cache docker-cli docker-cli-compose
