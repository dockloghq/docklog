# Stage 1: Build the Vue frontend
FROM node:22-alpine AS frontend-builder
WORKDIR /app/frontend
RUN npm install -g pnpm
COPY frontend/package.json frontend/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY frontend/ ./
RUN pnpm run build

# Stage 2: Build the Go backend (build entire package, not main.go alone)
FROM golang:1.26.4-alpine AS backend-builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend-builder /app/frontend/dist ./frontend/dist

ARG TARGETOS=linux
ARG TARGETARCH
ARG DOCKLOG_VERSION=1.1.1
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -ldflags="-s -w -X 'docklog/cli.Version=${DOCKLOG_VERSION}'" -o docklog .

# Stage 3: Final runtime image
FROM alpine:3.21
WORKDIR /app
RUN apk add --no-cache ca-certificates libc6-compat
COPY --from=backend-builder /app/docklog /usr/local/bin/docklog
COPY --from=backend-builder /app/frontend/dist ./frontend/dist
COPY --from=backend-builder /app/settings ./settings

# Keeps users and settings in a volume, even when none was given
VOLUME /app/data

EXPOSE 8000
# The long start period leaves time to compact a large database after an update
HEALTHCHECK --interval=30s --timeout=5s --start-period=5m --retries=3 \
    CMD port="${PORT:-8000}"; wget -q -O /dev/null "http://127.0.0.1:${port#:}/healthz" || exit 1
CMD ["docklog", "server"]
