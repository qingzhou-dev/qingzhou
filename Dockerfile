# syntax=docker/dockerfile:1

# ---- Stage 1: build the Vue frontend ----
FROM node:20-alpine AS web-builder
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci --ignore-scripts
COPY web/ ./
RUN npm run build

# ---- Stage 2: build the Go backend with the embedded frontend ----
FROM golang:1.27-alpine AS go-builder
WORKDIR /src
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
# embed the freshly built frontend into the binary
COPY --from=web-builder /web/dist ./internal/webdist/dist
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/qingzhou-server ./cmd/server

# ---- Stage 3: minimal runtime image ----
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -S app && adduser -S app -G app
WORKDIR /app
COPY --from=go-builder /out/qingzhou-server /app/qingzhou-server
# data (db + uploads) lives under /app/storage; mount a volume there
RUN mkdir -p /app/storage && chown -R app:app /app
USER app
ENV PORT=8080
EXPOSE 8080
VOLUME ["/app/storage"]
ENTRYPOINT ["/app/qingzhou-server"]
